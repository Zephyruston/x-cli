package browser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	wbHost  = "127.0.0.1"
	wbPort  = 10086
	wbURL   = "http://127.0.0.1:10086/command"
	timeout = 60 * time.Second
)

// Client wraps WebBridge HTTP API
type Client struct {
	session string
	httpCli *http.Client
}

// NewClient creates a WebBridge client with a named session
func NewClient(session string) *Client {
	return &Client{
		session: session,
		httpCli: &http.Client{Timeout: timeout},
	}
}

// wbRequest is the standard WebBridge command envelope
type wbRequest struct {
	Action  string `json:"action"`
	Args    any    `json:"args"`
	Session string `json:"session"`
}

// wbResponse is the standard WebBridge response envelope
type wbResponse struct {
	OK    bool           `json:"ok"`
	Error string         `json:"error"`
	Data  map[string]any `json:"data"`
}

// Navigate opens a URL in a new browser tab
func (c *Client) Navigate(ctx context.Context, url, groupTitle string) error {
	_, err := c.call(ctx, "navigate", map[string]any{
		"url":         url,
		"newTab":      true,
		"group_title": groupTitle,
	})
	return err
}

// Evaluate runs JavaScript in the browser context and returns the JSON-serialized result
func (c *Client) Evaluate(ctx context.Context, code string) (string, error) {
	resp, err := c.call(ctx, "evaluate", map[string]string{
		"code": code,
	})
	if err != nil {
		return "", err
	}
	val, ok := resp["value"]
	if !ok {
		return "", fmt.Errorf("no value in evaluate response")
	}
	switch v := val.(type) {
	case string:
		return v, nil
	default:
		b, _ := json.Marshal(v)
		return string(b), nil
	}
}

// CloseSession closes the browser session
func (c *Client) CloseSession(ctx context.Context) error {
	_, err := c.call(ctx, "close_session", map[string]any{})
	return err
}

// call sends a command to WebBridge and returns the data payload
func (c *Client) call(ctx context.Context, action string, args any) (map[string]any, error) {
	reqBody := wbRequest{
		Action:  action,
		Args:    args,
		Session: c.session,
	}
	b, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, wbURL, bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpCli.Do(req)
	if err != nil {
		return nil, fmt.Errorf("WebBridge request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var wbResp wbResponse
	if err := json.Unmarshal(body, &wbResp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	if !wbResp.OK {
		return nil, fmt.Errorf("WebBridge error: %s", wbResp.Error)
	}
	if wbResp.Data == nil {
		return nil, fmt.Errorf("empty response data")
	}
	return wbResp.Data, nil
}
