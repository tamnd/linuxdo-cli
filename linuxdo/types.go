package linuxdo

import (
	"fmt"
	"time"
)

// TopicList is the JSON envelope returned by the Discourse API.
type TopicList struct {
	TopicList struct {
		Topics []Topic `json:"topics"`
	} `json:"topic_list"`
}

// Topic is a single Discourse topic record.
type Topic struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	Slug       string `json:"slug"`
	ReplyCount int    `json:"reply_count"`
	CreatedAt  string `json:"created_at"`
	LikeCount  int    `json:"like_count"`
	Views      int    `json:"views"`
}

// TopicRecord is the output record emitted for every command.
type TopicRecord struct {
	Rank    int    `json:"rank"`
	Title   string `json:"title"`
	Replies int    `json:"replies"`
	Created string `json:"created"`
	Likes   int    `json:"likes"`
	Views   int    `json:"views"`
	URL     string `json:"url"`
}

func toRecord(t Topic, rank int, baseURL string) TopicRecord {
	created := t.CreatedAt
	if parsed, err := time.Parse(time.RFC3339, t.CreatedAt); err == nil {
		created = parsed.Format("2006-01-02")
	} else if parsed, err := time.Parse("2006-01-02T15:04:05.000Z", t.CreatedAt); err == nil {
		created = parsed.Format("2006-01-02")
	}
	return TopicRecord{
		Rank:    rank,
		Title:   t.Title,
		Replies: t.ReplyCount,
		Created: created,
		Likes:   t.LikeCount,
		Views:   t.Views,
		URL:     fmt.Sprintf("%s/t/%s/%d", baseURL, t.Slug, t.ID),
	}
}
