// Package leetcode is the library behind the leetcode command: the HTTP client,
// request shaping, and the typed data models for LeetCode.
//
// The client posts queries to the public LeetCode GraphQL endpoint at
// https://leetcode.com/graphql. No authentication is required. It sets a
// real User-Agent, paces requests, and retries transient 429/5xx errors with
// exponential backoff.
package leetcode

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to LeetCode.
const DefaultUserAgent = "leetcode/dev (+https://github.com/tamnd/leetcode-cli)"

// ErrNotFound is returned when the API returns a null result for a single item.
var ErrNotFound = errors.New("not found")

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://leetcode.com",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the LeetCode GraphQL API.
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

// graphQL POSTs a GraphQL query with variables and unmarshals the response into result.
func (c *Client) graphQL(ctx context.Context, query string, variables map[string]any, result any) error {
	payload := map[string]any{
		"query":     query,
		"variables": variables,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	url := c.cfg.BaseURL + "/graphql"

	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.post(ctx, url, body)
		if err == nil {
			return json.Unmarshal(b, result)
		}
		lastErr = err
		if !retry {
			return err
		}
	}
	return fmt.Errorf("graphql: %w", lastErr)
}

func (c *Client) post(ctx context.Context, url string, body []byte) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Content-Type", "application/json")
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

// ─── HTML stripping ────────────────────────────────────────────────────────────

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

func stripHTML(s string) string {
	s = htmlTagRe.ReplaceAllString(s, "")
	s = strings.TrimSpace(s)
	return s
}

// ─── public API ────────────────────────────────────────────────────────────────

const problemListQuery = `query problemsetQuestionList($categorySlug:String,$limit:Int,$skip:Int,$filters:QuestionListFilterInput){
  problemsetQuestionList:questionList(categorySlug:$categorySlug,limit:$limit,skip:$skip,filters:$filters){
    total:totalNum
    questions:data{frontendQuestionId:questionFrontendId,title,titleSlug,difficulty,topicTags{name}}
  }
}`

const dailyQuery = `query{activeDailyCodingChallengeQuestion{date,link,question{frontendQuestionId:questionFrontendId,title,titleSlug,difficulty,topicTags{name}}}}`

const questionQuery = `query($titleSlug:String!){question(titleSlug:$titleSlug){frontendQuestionId:questionFrontendId,title,titleSlug,difficulty,topicTags{name},content,exampleTestcaseList}}`

// Problems fetches the problem list, optionally filtered by difficulty.
// difficulty may be "" (all), "Easy", "Medium", or "Hard".
func (c *Client) Problems(ctx context.Context, difficulty string, skip, limit int) ([]Problem, error) {
	filters := map[string]any{}
	if difficulty != "" {
		filters["difficulty"] = difficulty
	}
	vars := map[string]any{
		"categorySlug": "",
		"skip":         skip,
		"limit":        limit,
		"filters":      filters,
	}
	var resp problemListResponse
	if err := c.graphQL(ctx, problemListQuery, vars, &resp); err != nil {
		return nil, err
	}
	if len(resp.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", resp.Errors[0].Message)
	}
	out := make([]Problem, 0, len(resp.Data.ProblemsetQuestionList.Questions))
	for i, q := range resp.Data.ProblemsetQuestionList.Questions {
		out = append(out, wireToProblem(q, skip+i+1))
	}
	return out, nil
}

// Daily returns today's daily coding challenge.
func (c *Client) Daily(ctx context.Context) (*DailyChallenge, error) {
	var resp dailyResponse
	if err := c.graphQL(ctx, dailyQuery, map[string]any{}, &resp); err != nil {
		return nil, err
	}
	if len(resp.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", resp.Errors[0].Message)
	}
	d := wireToDaily(resp.Data.ActiveDailyCodingChallengeQuestion, c.cfg.BaseURL)
	return &d, nil
}

// Question fetches full detail for a problem by titleSlug (e.g. "two-sum").
func (c *Client) Question(ctx context.Context, slug string) (*QuestionDetail, error) {
	vars := map[string]any{"titleSlug": slug}
	var resp questionResponse
	if err := c.graphQL(ctx, questionQuery, vars, &resp); err != nil {
		return nil, err
	}
	if len(resp.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", resp.Errors[0].Message)
	}
	if resp.Data.Question == nil {
		return nil, ErrNotFound
	}
	q := wireToQuestion(*resp.Data.Question)
	return &q, nil
}
