package linuxdo_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tamnd/linuxdo-cli/linuxdo"
)

const mockTopicsResponse = `{
  "topic_list": {
    "topics": [
      {
        "id": 1001,
        "title": "Go 1.22 Released",
        "slug": "go-1-22-released",
        "reply_count": 42,
        "created_at": "2024-02-06T15:00:00.000Z",
        "like_count": 150,
        "views": 3200
      },
      {
        "id": 1002,
        "title": "Rust vs Go Performance",
        "slug": "rust-vs-go-performance",
        "reply_count": 88,
        "created_at": "2024-02-05T10:30:00.000Z",
        "like_count": 220,
        "views": 5100
      }
    ]
  }
}`

func newTestClient(ts *httptest.Server) *linuxdo.Client {
	cfg := linuxdo.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return linuxdo.NewClient(cfg)
}

func TestTopicsParses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockTopicsResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	topics, err := c.Topics(context.Background(), "/hot.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) != 2 {
		t.Fatalf("got %d topics, want 2", len(topics))
	}

	tp := topics[0]
	if tp.Rank != 1 {
		t.Errorf("rank = %d, want 1", tp.Rank)
	}
	if tp.Title != "Go 1.22 Released" {
		t.Errorf("title = %q", tp.Title)
	}
	if tp.Replies != 42 {
		t.Errorf("replies = %d, want 42", tp.Replies)
	}
	if tp.Created != "2024-02-06" {
		t.Errorf("created = %q, want 2024-02-06", tp.Created)
	}
	if tp.Likes != 150 {
		t.Errorf("likes = %d, want 150", tp.Likes)
	}
	if tp.Views != 3200 {
		t.Errorf("views = %d, want 3200", tp.Views)
	}
	want := srv.URL + "/t/go-1-22-released/1001"
	if tp.URL != want {
		t.Errorf("url = %q, want %q", tp.URL, want)
	}
}

func TestTopicsSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(mockTopicsResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.Topics(context.Background(), "/hot.json")
	if err != nil {
		t.Fatal(err)
	}
}

func TestTopicsPathIsForwarded(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(mockTopicsResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.Topics(context.Background(), "/top/weekly.json")
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/top/weekly.json" {
		t.Errorf("path = %q, want /top/weekly.json", gotPath)
	}
}

func TestTopicsRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(mockTopicsResponse))
	}))
	defer srv.Close()

	cfg := linuxdo.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := linuxdo.NewClient(cfg)

	start := time.Now()
	_, err := c.Topics(context.Background(), "/hot.json")
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestTopicsNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.Topics(context.Background(), "/hot.json")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestTopicsRankIsSequential(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockTopicsResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	topics, err := c.Topics(context.Background(), "/latest.json")
	if err != nil {
		t.Fatal(err)
	}
	for i, tp := range topics {
		if tp.Rank != i+1 {
			t.Errorf("topics[%d].Rank = %d, want %d", i, tp.Rank, i+1)
		}
	}
}
