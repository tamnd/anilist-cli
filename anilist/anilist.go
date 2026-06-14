// Package anilist is the library behind the anilist command line:
// the HTTP client, request shaping, and the typed data models for the
// AniList anime and manga database (graphql.anilist.co).
//
// The AniList API is a GraphQL endpoint that accepts POST requests with a
// JSON body containing a "query" field and optional "variables". No API key
// or authentication required.
package anilist

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"
)

// Host is the AniList GraphQL API host.
const Host = "graphql.anilist.co"

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://graphql.anilist.co",
		UserAgent: "Mozilla/5.0 (compatible; anilist-cli/dev; +https://github.com/tamnd/anilist-cli)",
		Rate:      500 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to the AniList GraphQL API over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// gqlRequest is the JSON body sent to the GraphQL endpoint.
type gqlRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

const searchQuery = `query ($search: String, $type: MediaType, $perPage: Int) {
  Page(page: 1, perPage: $perPage) {
    media(search: $search, type: $type, sort: POPULARITY_DESC) {
      id
      title { romaji english }
      type
      episodes
      chapters
      status
      averageScore
      genres
      description(asHtml: false)
      siteUrl
    }
  }
}`

const mediaQuery = `query ($id: Int) {
  Media(id: $id) {
    id
    title { romaji english }
    type
    episodes
    chapters
    status
    averageScore
    genres
    description(asHtml: false)
    siteUrl
  }
}`

const topQuery = `query ($type: MediaType, $perPage: Int) {
  Page(page: 1, perPage: $perPage) {
    media(type: $type, sort: POPULARITY_DESC) {
      id
      title { romaji english }
      type
      episodes
      chapters
      status
      averageScore
      genres
      description(asHtml: false)
      siteUrl
    }
  }
}`

const characterQuery = `query ($search: String) {
  Character(search: $search) {
    id
    name { full }
    description
    gender
    dateOfBirth { year month day }
  }
}`

// Search queries media by keyword. mediaType may be "ANIME", "MANGA", or ""
// for both. limit caps the number of results returned (0 uses the default of 20).
func (c *Client) Search(ctx context.Context, query string, mediaType string, limit int) ([]Media, error) {
	n := limit
	if n <= 0 {
		n = 20
	}
	if n > 50 {
		n = 50
	}

	vars := map[string]any{
		"search":  query,
		"perPage": n,
	}
	if mediaType != "" {
		vars["type"] = mediaType
	}

	body, err := c.post(ctx, gqlRequest{Query: searchQuery, Variables: vars})
	if err != nil {
		return nil, err
	}

	var resp pageResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode search response: %w", err)
	}

	raw := resp.Data.Page.Media
	items := make([]Media, 0, len(raw))
	for i, r := range raw {
		items = append(items, toMedia(i+1, r))
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

// Top returns the most popular anime or manga. mediaType must be "ANIME" or "MANGA".
// limit caps the number of results (0 uses 10).
func (c *Client) Top(ctx context.Context, mediaType string, limit int) ([]Media, error) {
	n := limit
	if n <= 0 {
		n = 10
	}
	if n > 50 {
		n = 50
	}
	vars := map[string]any{
		"perPage": n,
	}
	if mediaType != "" {
		vars["type"] = mediaType
	}
	body, err := c.post(ctx, gqlRequest{Query: topQuery, Variables: vars})
	if err != nil {
		return nil, err
	}
	var resp pageResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode top response: %w", err)
	}
	raw := resp.Data.Page.Media
	items := make([]Media, 0, len(raw))
	for i, r := range raw {
		items = append(items, toMedia(i+1, r))
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

// Character searches for a character by name.
func (c *Client) Character(ctx context.Context, search string) (Character, error) {
	vars := map[string]any{"search": search}
	body, err := c.post(ctx, gqlRequest{Query: characterQuery, Variables: vars})
	if err != nil {
		return Character{}, err
	}
	var resp characterResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return Character{}, fmt.Errorf("decode character response: %w", err)
	}
	return toCharacter(resp.Data.Character), nil
}

// Media fetches a single media entry by its AniList integer ID.
func (c *Client) Media(ctx context.Context, id int) (Media, error) {
	vars := map[string]any{"id": id}
	body, err := c.post(ctx, gqlRequest{Query: mediaQuery, Variables: vars})
	if err != nil {
		return Media{}, err
	}

	var resp mediaResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return Media{}, fmt.Errorf("decode media response: %w", err)
	}
	return toMedia(0, resp.Data.Media), nil
}

// post marshals req to JSON, POSTs it to the GraphQL endpoint, retries on
// transient errors, and returns the raw response body.
func (c *Client) post(ctx context.Context, req gqlRequest) ([]byte, error) {
	b, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, b)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("post %s: %w", c.cfg.BaseURL, lastErr)
}

func (c *Client) do(ctx context.Context, reqBody []byte) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL, bytes.NewReader(reqBody))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.http.Do(req)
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

	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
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
	return min(time.Duration(attempt)*500*time.Millisecond, 5*time.Second)
}

var htmlTag = regexp.MustCompile(`<[^>]*>`)

func stripHTML(s string) string {
	s = htmlTag.ReplaceAllString(s, "")
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

func toMedia(rank int, r rawMedia) Media {
	return Media{
		Rank:         rank,
		ID:           r.ID,
		TitleRomaji:  r.Title.Romaji,
		TitleEnglish: r.Title.English,
		Type:         r.Type,
		Episodes:     r.Episodes,
		Chapters:     r.Chapters,
		Status:       r.Status,
		Score:        r.AverageScore,
		Genres:       r.Genres,
		Description:  stripHTML(r.Description),
		SiteURL:      r.SiteURL,
	}
}

func toCharacter(r rawCharacter) Character {
	var birth string
	d := r.DateOfBirth
	if d.Year > 0 || d.Month > 0 || d.Day > 0 {
		if d.Year > 0 {
			birth = strconv.Itoa(d.Year) + "-" +
				fmt.Sprintf("%02d", d.Month) + "-" +
				fmt.Sprintf("%02d", d.Day)
		} else {
			birth = fmt.Sprintf("%02d-%02d", d.Month, d.Day)
		}
	}
	return Character{
		ID:     r.ID,
		Name:   r.Name.Full,
		Gender: r.Gender,
		Birth:  birth,
	}
}
