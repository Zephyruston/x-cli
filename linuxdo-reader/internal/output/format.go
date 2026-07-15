package output

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/cl/linuxdo-reader/internal/model"
)

// FormatJSON outputs the topic as JSON: {"ok": true, "data": {...}}
func FormatJSON(topic *model.Topic, w Writer) error {
	resp := map[string]any{
		"ok": true,
		"data": map[string]any{
			"title":       topic.Title,
			"url":         topic.URL,
			"author":      topic.Author,
			"created_at":  topic.CreatedAt.Format(time.RFC3339),
			"posts_count": topic.PostsCount,
			"fetched":     len(topic.Posts),
			"views":       topic.Views,
			"like_count":  topic.LikeCount,
			"posts":       topic.Posts,
		},
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(resp)
}

// FormatMarkdown outputs the topic as Markdown dump
func FormatMarkdown(topic *model.Topic, w Writer) error {
	var sb strings.Builder

	// Header
	sb.WriteString(fmt.Sprintf("# %s\n\n", topic.Title))
	sb.WriteString(fmt.Sprintf("> **来源**: %s\n", topic.URL))
	sb.WriteString(fmt.Sprintf("> **作者**: %s | **发布于**: %s\n", topic.Author, topic.CreatedAt.Format("2006-01-02")))
	sb.WriteString(fmt.Sprintf("> **帖子数**: %d (已获取 %d) | **浏览**: %d | **点赞**: %d\n\n",
		topic.PostsCount, len(topic.Posts), topic.Views, topic.LikeCount))
	sb.WriteString("---\n\n")

	// Table of contents
	sb.WriteString("## 目录\n\n")
	for _, p := range topic.Posts {
		label := firstLine(p.Content)
		if label == "" {
			label = fmt.Sprintf("Post #%d", p.PostNumber)
		}
		sb.WriteString(fmt.Sprintf("- [Post #%d] %s (`%s`)\n", p.PostNumber, label, p.Username))
	}
	sb.WriteString("\n---\n\n")

	// Posts
	for _, p := range topic.Posts {
		sb.WriteString(fmt.Sprintf("### Post #%d\n\n", p.PostNumber))
		sb.WriteString(fmt.Sprintf("**@%s** · %s · 👍 %d\n\n", p.Username, p.CreatedAt.Format("2006-01-02 15:04"), p.LikeCount))
		sb.WriteString(p.Content)
		sb.WriteString("\n\n---\n\n")
	}

	_, err := w.WriteString(sb.String())
	return err
}

// FormatTopicsJSON outputs the topic list as JSON: {"ok": true, "data": {"category_url": "...", "count": N, "topics": [...]}}
func FormatTopicsJSON(items []model.TopicListItem, categoryURL string, w Writer) error {
	resp := map[string]any{
		"ok":           true,
		"category_url": categoryURL,
		"count":        len(items),
		"topics":       items,
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(resp)
}

// FormatTopicsMarkdown outputs the topic list as a Markdown table
func FormatTopicsMarkdown(items []model.TopicListItem, categoryURL string, w Writer) error {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Topic List\n\n"))
	sb.WriteString(fmt.Sprintf("> **来源**: %s\n", categoryURL))
	sb.WriteString(fmt.Sprintf("> **总数**: %d\n\n", len(items)))

	if len(items) == 0 {
		sb.WriteString("_No topics found._\n")
		_, err := w.WriteString(sb.String())
		return err
	}

	sb.WriteString("| # | Title | Author | Posts | Views | Last Activity |\n")
	sb.WriteString("|---|-------|--------|------:|------:|---------------|\n")
	for i, item := range items {
		title := strings.ReplaceAll(item.Title, "|", "\\|")
		sb.WriteString(fmt.Sprintf("| %d | [%s](%s) | @%s | %s | %s | %s |\n",
			i+1, title, item.URL, item.Author, item.Posts, item.Views, item.LastActivity))
	}
	sb.WriteString("\n")

	_, err := w.WriteString(sb.String())
	return err
}

// firstLine returns the first line of text, truncated
func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.Index(s, "\n"); idx >= 0 {
		s = s[:idx]
	}
	if len(s) > 80 {
		s = s[:77] + "..."
	}
	return s
}
