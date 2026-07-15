package model

import (
	"time"
)

// Topic represents a Discourse forum topic
type Topic struct {
	Title      string    `json:"title"`
	URL        string    `json:"url"`
	Author     string    `json:"author"`
	CreatedAt  time.Time `json:"created_at"`
	PostsCount int       `json:"posts_count"`
	Views      int       `json:"views"`
	LikeCount  int       `json:"like_count"`
	Tags       []string  `json:"tags,omitempty"`
	Posts      []Post    `json:"posts"`
}

// Post represents a single post within a topic
type Post struct {
	ID          int       `json:"id"`
	PostNumber  int       `json:"post_number"`
	Username    string    `json:"username"`
	UserID      int       `json:"user_id"`
	Content     string    `json:"content"`      // plain text (HTML stripped)
	ContentHTML string    `json:"content_html"` // original cooked HTML
	CreatedAt   time.Time `json:"created_at"`
	LikeCount   int       `json:"like_count"`
	ReplyCount  int       `json:"reply_count"`
	Reads       int       `json:"reads"`
}

// APITopicResponse is the raw JSON from Discourse API /t/{id}.json
type APITopicResponse struct {
	Title      string `json:"title"`
	PostsCount int    `json:"posts_count"`
	Views      int    `json:"views"`
	LikeCount  int    `json:"like_count"`
	CreatedAt  string `json:"created_at"`
	PostStream struct {
		Posts  []APIPost `json:"posts"`
		Stream []int     `json:"stream"`
	} `json:"post_stream"`
	Details struct {
		CreatedBy struct {
			Username string `json:"username"`
		} `json:"created_by"`
	} `json:"details"`
}

// APIPost is a single post from the Discourse API
type APIPost struct {
	ID         int    `json:"id"`
	PostNumber int    `json:"post_number"`
	Username   string `json:"username"`
	UserID     int    `json:"user_id"`
	Cooked     string `json:"cooked"`
	CreatedAt  string `json:"created_at"`
	LikeCount  int    `json:"like_count"`
	ReplyCount int    `json:"reply_count"`
	Reads      int    `json:"reads"`
}

// TopicListItem represents a single row in a category topic list
type TopicListItem struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	URL            string `json:"url"`
	Author         string `json:"author"`
	Posts          string `json:"posts"`
	Views          string `json:"views"`
	LastActivity   string `json:"last_activity"`
	LastActivityTS string `json:"last_activity_ts,omitempty"`
}

// ReadOptions controls which posts Read() returns
type ReadOptions struct {
	FirstPostOnly bool   // only return post #1 (OP's original content)
	Author        string // only return posts by this user (empty = all)
}
