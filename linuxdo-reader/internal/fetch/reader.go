package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/cl/linuxdo-reader/internal/browser"
	"github.com/cl/linuxdo-reader/internal/model"
	"golang.org/x/net/html"
)

const (
	wbSession = "linuxdo-reader"
)

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

// Reader handles fetching topic data entirely through WebBridge
type Reader struct{}

// NewReader creates a new Reader
func NewReader() *Reader {
	return &Reader{}
}

// Read fetches posts from a linux.do topic URL using WebBridge only
// opts controls which posts are returned (filter by author or first-post only)
func (r *Reader) Read(ctx context.Context, topicURL string, opts model.ReadOptions) (*model.Topic, error) {
	topicID, err := extractTopicID(topicURL)
	if err != nil {
		return nil, err
	}

	wbCli := browser.NewClient(wbSession)
	if err := wbCli.Navigate(ctx, topicURL, "linuxdo-reader"); err != nil {
		return nil, fmt.Errorf("WebBridge navigate failed: %w", err)
	}
	time.Sleep(3 * time.Second)

	// Step 1: Fetch first page (metadata + first ~20 posts)
	apiURL := fmt.Sprintf("https://linux.do/t/topic/%d.json?page=0", topicID)
	topic, apiResp, err := r.fetchFirstPage(ctx, wbCli, apiURL)
	if err != nil {
		_ = wbCli.CloseSession(ctx)
		return nil, fmt.Errorf("fetch first page: %w", err)
	}
	topic.URL = strings.TrimSuffix(topicURL, "/")
	topic.PostsCount = apiResp.PostsCount

	// Deduplicated post map (keyed by post_number)
	postMap := make(map[int]model.Post)
	for _, p := range apiResp.PostStream.Posts {
		postMap[p.PostNumber] = apiPostToModel(p)
	}

	// --first-post: only need post #1 from the first page, skip all pagination
	if opts.FirstPostOnly {
		topic.PostsCount = 1
		if p, ok := postMap[1]; ok {
			topic.Posts = []model.Post{p}
		} else {
			topic.Posts = []model.Post{}
		}
		_ = wbCli.CloseSession(ctx)
		return topic, nil
	}

	// Early return if all posts fit in first page
	allFetched := len(apiResp.PostStream.Posts) >= apiResp.PostsCount || apiResp.PostsCount <= 20
	if allFetched {
		topic.Posts = filterPosts(sortedPosts(postMap), opts.Author)
		_ = wbCli.CloseSession(ctx)
		return topic, nil
	}

	// Step 2: Fetch remaining pages incrementally (page=2, 3, ...)
	// Discourse pagination: page=0 (1-20), page=1 (duplicate), page=2 (21+), etc.
	for page := 2; ; page++ {
		pageURL := fmt.Sprintf("https://linux.do/t/topic/%d.json?page=%d", topicID, page)
		pagePosts, err := r.fetchPosts(ctx, wbCli, pageURL)
		if err != nil {
			_ = wbCli.CloseSession(ctx)
			return nil, fmt.Errorf("fetch page %d: %w", page, err)
		}

		if len(pagePosts) == 0 {
			break
		}

		newCount := 0
		for _, p := range pagePosts {
			if _, exists := postMap[p.PostNumber]; !exists {
				if len(postMap) < apiResp.PostsCount {
					postMap[p.PostNumber] = p
					newCount++
				}
			}
		}

		if newCount == 0 || len(postMap) >= apiResp.PostsCount {
			break
		}
	}

	_ = wbCli.CloseSession(ctx)
	topic.Posts = filterPosts(sortedPosts(postMap), opts.Author)
	return topic, nil
}

// filterPosts filters a post slice by author username.
// Empty author means no filtering.
func filterPosts(posts []model.Post, author string) []model.Post {
	if author == "" {
		return posts
	}
	out := make([]model.Post, 0, len(posts))
	for _, p := range posts {
		if p.Username == author {
			out = append(out, p)
		}
	}
	return out
}

// fetchFirstPage fetches the first page and returns full topic metadata
func (r *Reader) fetchFirstPage(ctx context.Context, cli *browser.Client, apiURL string) (*model.Topic, *model.APITopicResponse, error) {
	code := fmt.Sprintf(
		`fetch("%s").then(function(r){ return r.json(); }).then(function(d){ return JSON.stringify(d); }).catch(function(e){ return JSON.stringify({error: e.message}); })`,
		apiURL,
	)

	result, err := cli.Evaluate(ctx, code)
	if err != nil {
		return nil, nil, err
	}

	var errResp map[string]any
	if err := json.Unmarshal([]byte(result), &errResp); err == nil {
		if errMsg, ok := errResp["error"].(string); ok {
			return nil, nil, fmt.Errorf("WebBridge error: %s", errMsg)
		}
	}

	var apiResp model.APITopicResponse
	if err := json.Unmarshal([]byte(result), &apiResp); err != nil {
		return nil, nil, fmt.Errorf("decode JSON: %w", err)
	}

	topic := &model.Topic{
		Title:      apiResp.Title,
		PostsCount: apiResp.PostsCount,
		Views:      apiResp.Views,
		LikeCount:  apiResp.LikeCount,
		Author:     apiResp.Details.CreatedBy.Username,
	}
	if apiResp.CreatedAt != "" {
		if t, err := time.Parse(time.RFC3339, apiResp.CreatedAt); err == nil {
			topic.CreatedAt = t
		}
	}
	return topic, &apiResp, nil
}

// fetchPosts fetches posts from a given API URL and returns model.Post slice
func (r *Reader) fetchPosts(ctx context.Context, cli *browser.Client, apiURL string) ([]model.Post, error) {
	code := fmt.Sprintf(
		`fetch("%s").then(function(r){ return r.json(); }).then(function(d){ var posts=(d.post_stream.posts||[]).map(function(p){ return {num:p.post_number, user:p.username, text:(p.cooked||"").replace(/<[^>]*>/g,"").trim()}; }); return JSON.stringify(posts); }).catch(function(e){ return JSON.stringify({error:e.message}); })`,
		apiURL,
	)

	result, err := cli.Evaluate(ctx, code)
	if err != nil {
		return nil, err
	}

	var errResp map[string]any
	if err := json.Unmarshal([]byte(result), &errResp); err == nil {
		if errMsg, ok := errResp["error"].(string); ok {
			return nil, fmt.Errorf("WebBridge error: %s", errMsg)
		}
	}

	var postsData []struct {
		Num  int    `json:"num"`
		User string `json:"user"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(result), &postsData); err != nil {
		return nil, fmt.Errorf("parse posts: %w", err)
	}

	posts := make([]model.Post, 0, len(postsData))
	for _, p := range postsData {
		posts = append(posts, model.Post{
			PostNumber: p.Num,
			Username:   p.User,
			Content:    p.Text,
		})
	}
	return posts, nil
}

// FetchTopicMeta fetches only the topic metadata (title, author) without fetching posts
func (r *Reader) FetchTopicMeta(ctx context.Context, topicURL string) (*model.Topic, error) {
	topicID, err := extractTopicID(topicURL)
	if err != nil {
		return nil, err
	}

	wbCli := browser.NewClient(wbSession)
	if err := wbCli.Navigate(ctx, topicURL, "linuxdo-reader"); err != nil {
		return nil, fmt.Errorf("WebBridge navigate failed: %w", err)
	}
	time.Sleep(3 * time.Second)

	apiURL := fmt.Sprintf("https://linux.do/t/topic/%d.json?page=0", topicID)
	topic, _, err := r.fetchFirstPage(ctx, wbCli, apiURL)
	_ = wbCli.CloseSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch topic meta: %w", err)
	}
	topic.URL = strings.TrimSuffix(topicURL, "/")
	return topic, nil
}

// FetchTopicList extracts the topic list from a category page via DOM scraping
func (r *Reader) FetchTopicList(ctx context.Context, categoryURL string) ([]model.TopicListItem, error) {
	wbCli := browser.NewClient(wbSession)
	if err := wbCli.Navigate(ctx, categoryURL, "linuxdo-reader"); err != nil {
		return nil, fmt.Errorf("WebBridge navigate failed: %w", err)
	}
	time.Sleep(3 * time.Second)

	code := `(() => {
		const rows = document.querySelectorAll("tr.topic-list-item");
		return Array.from(rows).map(row => {
			const titleLink = row.querySelector("a.title.raw-link.raw-topic-link");
			const posterLinks = row.querySelectorAll("td.posters a[data-user-card]");
			const postCount = row.querySelector("td.num.posts-map .number");
			const viewCount = row.querySelector("td.num.views .number");
			const activity = row.querySelector("td.activity a.post-activity span.relative-date");
			return {
				id: titleLink ? titleLink.getAttribute("data-topic-id") : null,
				title: titleLink ? titleLink.textContent.trim() : null,
				url: titleLink ? "https://linux.do" + titleLink.getAttribute("href") : null,
				author: posterLinks.length > 0 ? posterLinks[0].getAttribute("href").replace(/^\/u\//, "") : null,
				posts: postCount ? postCount.textContent.trim() : null,
				views: viewCount ? viewCount.textContent.trim() : null,
				last_activity: activity ? activity.textContent.trim() : null,
				last_activity_ts: activity ? activity.getAttribute("data-time") : null
			};
		});
	})()`

	result, err := wbCli.Evaluate(ctx, code)
	if err != nil {
		_ = wbCli.CloseSession(ctx)
		return nil, fmt.Errorf("extract topic list: %w", err)
	}

	var raw []map[string]any
	if err := json.Unmarshal([]byte(result), &raw); err != nil {
		_ = wbCli.CloseSession(ctx)
		return nil, fmt.Errorf("parse topic list: %w", err)
	}

	items := make([]model.TopicListItem, 0, len(raw))
	for _, entry := range raw {
		item := model.TopicListItem{
			ID:             asString(entry["id"]),
			Title:          asString(entry["title"]),
			URL:            asString(entry["url"]),
			Author:         asString(entry["author"]),
			Posts:          asString(entry["posts"]),
			Views:          asString(entry["views"]),
			LastActivity:   asString(entry["last_activity"]),
			LastActivityTS: asString(entry["last_activity_ts"]),
		}
		if item.ID != "" && item.Title != "" {
			items = append(items, item)
		}
	}

	_ = wbCli.CloseSession(ctx)
	return items, nil
}

// asString converts an interface{} value to string, empty if not convertible
func asString(v any) string {
	if v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

// apiPostToModel converts an API post (with full HTML) to the model
func apiPostToModel(p model.APIPost) model.Post {
	post := model.Post{
		ID:          p.ID,
		PostNumber:  p.PostNumber,
		Username:    p.Username,
		UserID:      p.UserID,
		ContentHTML: p.Cooked,
		Content:     stripHTML(p.Cooked),
		LikeCount:   p.LikeCount,
		ReplyCount:  p.ReplyCount,
		Reads:       p.Reads,
	}
	if p.CreatedAt != "" {
		if t, err := time.Parse(time.RFC3339, p.CreatedAt); err == nil {
			post.CreatedAt = t
		}
	}
	return post
}

// stripHTML removes HTML tags and decodes entities, preserving text content
func stripHTML(raw string) string {
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return htmlTagRe.ReplaceAllString(html.UnescapeString(raw), "")
	}

	var buf strings.Builder
	textExtract(doc, &buf)
	text := buf.String()

	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	var clean []string
	for _, line := range lines {
		clean = append(clean, strings.TrimRight(line, " \t"))
	}
	text = strings.Join(clean, "\n")
	text = regexp.MustCompile(`\n{3,}`).ReplaceAllString(text, "\n\n")
	return strings.TrimSpace(text)
}

// textExtract recursively extracts text nodes from HTML
func textExtract(n *html.Node, buf *strings.Builder) {
	if n.Type == html.TextNode {
		buf.WriteString(n.Data)
	}
	if n.Type == html.ElementNode {
		switch n.Data {
		case "br", "p", "div", "li", "tr", "blockquote", "pre":
			buf.WriteString("\n")
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		textExtract(c, buf)
	}
	if n.Type == html.ElementNode {
		switch n.Data {
		case "p", "div", "li", "tr", "blockquote", "pre":
			buf.WriteString("\n")
		}
	}
}

// extractTopicID extracts the numeric topic ID from a URL
// Supports: /t/topic/12345, /t/12345, /t/12345/slug
func extractTopicID(rawURL string) (int, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return 0, err
	}
	segs := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i, seg := range segs {
		if (seg == "t" || seg == "topic") && i+1 < len(segs) {
			if id, err := strconv.Atoi(segs[i+1]); err == nil {
				return id, nil
			}
		}
		if i == 1 && segs[0] == "t" {
			if id, err := strconv.Atoi(seg); err == nil {
				return id, nil
			}
		}
	}
	return 0, fmt.Errorf("cannot extract topic ID from URL: %s", rawURL)
}

// sortPosts sorts posts by post_number in-place
func sortPosts(posts []model.Post) {
	for i := 1; i < len(posts); i++ {
		j := i
		for j > 0 && posts[j].PostNumber < posts[j-1].PostNumber {
			posts[j], posts[j-1] = posts[j-1], posts[j]
			j--
		}
	}
}

// sortedPosts returns model.Post slice sorted by post_number from a map
func sortedPosts(m map[int]model.Post) []model.Post {
	posts := make([]model.Post, 0, len(m))
	for _, p := range m {
		posts = append(posts, p)
	}
	sortPosts(posts)
	return posts
}
