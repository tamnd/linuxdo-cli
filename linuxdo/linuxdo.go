// Package linuxdo is the library behind the linuxdo command: the HTTP client,
// request shaping, and the typed data models for linux.do.
//
// The client fetches from the public Discourse JSON API at https://linux.do.
// No authentication is required. It sets a real User-Agent, paces requests,
// and retries transient 429/5xx errors with exponential backoff.
package linuxdo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Host is the hostname this client talks to.
const Host = "linux.do"

// DefaultUserAgent identifies the client to linux.do.
const DefaultUserAgent = "linuxdo/dev (+https://github.com/tamnd/linuxdo-cli)"

// Config holds constructor parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults for linux.do.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://linux.do",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the linux.do Discourse JSON API.
type Client struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

// Topics fetches topics from the given path (e.g. "/hot.json", "/latest.json",
// "/top/weekly.json") and returns the parsed list as TopicRecord values.
func (c *Client) Topics(ctx context.Context, path string) ([]TopicRecord, error) {
	url := c.cfg.BaseURL + path

	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.get(ctx, url)
		if err == nil {
			var list TopicList
			if err := json.Unmarshal(b, &list); err != nil {
				return nil, fmt.Errorf("decode topics: %w", err)
			}
			records := make([]TopicRecord, 0, len(list.TopicList.Topics))
			for i, t := range list.TopicList.Topics {
				records = append(records, toRecord(t, i+1, c.cfg.BaseURL))
			}
			return records, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("topics %s: %w", path, lastErr)
}

func (c *Client) get(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
