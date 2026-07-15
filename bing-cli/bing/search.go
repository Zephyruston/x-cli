package bing

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"bing-cli/browser"
)

// bingRedirectRe matches the real target URL embedded in Bing's /ck/a redirect page.
var bingRedirectRe = regexp.MustCompile(`https?://[a-zA-Z0-9][a-zA-Z0-9._/-]*[a-zA-Z0-9/]`)

// Result is one item in the Bing search result list.
type Result struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Snippet  string `json:"snippet"`
	Source   string `json:"source"`
	BingHref string `json:"-"` // internal: encrypted redirect URL (in, never out)
}

// UnmarshalJSON accepts bingHref from the JS extractor but treats it as transient.
func (r *Result) UnmarshalJSON(data []byte) error {
	type Alias Result
	aux := &struct {
		BingHref string `json:"bingHref"`
		*Alias
	}{
		Alias: (*Alias)(r),
	}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	r.BingHref = aux.BingHref
	return nil
}

// MarshalJSON strips the internal BingHref field from output.
func (r Result) MarshalJSON() ([]byte, error) {
	type Alias Result
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(&r),
	})
}

// extractorJS is the verified evaluate call from archaeology.
// Bing wraps results in li.b_algo:
//   - title: h2 a innerText
//   - url: cite innerText (display URL; Bing encrypts the real href in a u= param)
//   - snippet: p innerText
//   - source: cite text (same as URL domain)
const extractorJS = `(() => {
  const items = document.querySelectorAll("li.b_algo");
  return JSON.stringify(Array.from(items).map(el => {
    const h2 = el.querySelector("h2 a");
    const cite = el.querySelector("cite");
    const p = el.querySelector("p");
    return {
      title: h2 ? h2.innerText.trim() : "",
      url: cite ? cite.innerText.trim() : "",
      snippet: p ? p.innerText.trim().replace(/\s+/g, " ").slice(0, 300) : "",
      source: cite ? cite.innerText.trim() : "",
      bingHref: h2 ? h2.getAttribute("href") : ""
    };
  }));
})()`

// resolveBingURL follows Bing's /ck/a redirect and extracts the real target URL
// from the HTML response body.
func resolveBingURL(bingURL string) string {
	if !strings.Contains(bingURL, "/ck/a") || !strings.Contains(bingURL, "u=") {
		return bingURL
	}
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get(bingURL)
	if err != nil {
		return bingURL
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return bingURL
	}
	body, _ := io.ReadAll(resp.Body)
	matches := bingRedirectRe.FindAllString(string(body), -1)
	for _, m := range matches {
		if !strings.Contains(m, "bing.com/ck") {
			return m
		}
	}
	return bingURL
}

// Search navigates to the Bing SERP and extracts organic results.
func Search(client *browser.Client, query string, limit int) ([]Result, error) {
	if query == "" {
		return nil, fmt.Errorf("query is empty")
	}
	if limit <= 0 {
		limit = 10
	}

	searchURL := fmt.Sprintf(
		"https://www.bing.com/search?q=%s",
		strings.ReplaceAll(query, " ", "+"),
	)
	if err := client.Navigate(searchURL); err != nil {
		return nil, fmt.Errorf("navigate: %w", err)
	}

	raw, err := client.Evaluate(extractorJS)
	if err != nil {
		return nil, fmt.Errorf("extract: %w", err)
	}

	// Daemon wraps evaluate results as {"type":"string","value":"<json>"}.
	var env struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("unpack evaluate envelope: %w", err)
	}
	if env.Type != "string" {
		return nil, fmt.Errorf("expected evaluate type=string, got %q", env.Type)
	}

	var results []Result
	if err := json.Unmarshal([]byte(env.Value), &results); err != nil {
		return nil, fmt.Errorf("parse results: %w", err)
	}

	if len(results) > limit {
		results = results[:limit]
	}

	// Resolve Bing's encrypted /ck/a redirects to real URLs.
	for i := range results {
		if results[i].BingHref != "" && strings.Contains(results[i].BingHref, "/ck/a") {
			results[i].URL = resolveBingURL(results[i].BingHref)
		}
	}

	return results, nil
}
