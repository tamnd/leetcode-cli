package leetcode_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/leetcode-cli/leetcode"
)

func newTestClient(ts *httptest.Server) *leetcode.Client {
	cfg := leetcode.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return leetcode.NewClient(cfg)
}

// ─── mock responses ───────────────────────────────────────────────────────────

const mockProblemsResponse = `{
  "data": {
    "problemsetQuestionList": {
      "total": 3958,
      "questions": [
        {
          "frontendQuestionId": "1",
          "title": "Two Sum",
          "titleSlug": "two-sum",
          "difficulty": "Easy",
          "topicTags": [{"name": "Array"}, {"name": "Hash Table"}]
        },
        {
          "frontendQuestionId": "2",
          "title": "Add Two Numbers",
          "titleSlug": "add-two-numbers",
          "difficulty": "Medium",
          "topicTags": [{"name": "Linked List"}, {"name": "Math"}, {"name": "Recursion"}, {"name": "Extra"}]
        }
      ]
    }
  }
}`

const mockDailyResponse = `{
  "data": {
    "activeDailyCodingChallengeQuestion": {
      "date": "2024-03-15",
      "link": "/problems/two-sum/",
      "question": {
        "frontendQuestionId": "1",
        "title": "Two Sum",
        "titleSlug": "two-sum",
        "difficulty": "Easy",
        "topicTags": [{"name": "Array"}]
      }
    }
  }
}`

const mockQuestionResponse = `{
  "data": {
    "question": {
      "frontendQuestionId": "1",
      "title": "Two Sum",
      "titleSlug": "two-sum",
      "difficulty": "Easy",
      "topicTags": [{"name": "Array"}, {"name": "Hash Table"}],
      "content": "<p>Given an array of integers <code>nums</code>, return indices.</p>",
      "exampleTestcaseList": ["[2,7,11,15]\n9", "[3,2,4]\n6"]
    }
  }
}`

const mockQuestionNullResponse = `{
  "data": {
    "question": null
  }
}`

const mockGraphQLErrorResponse = `{
  "errors": [{"message": "internal server error"}]
}`

// ─── tests ────────────────────────────────────────────────────────────────────

func TestProblemsUserAgent(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(mockProblemsResponse))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Problems(context.Background(), "", 0, 2)
	if err != nil {
		t.Fatal(err)
	}
}

func TestProblemsParses(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockProblemsResponse))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	problems, err := c.Problems(context.Background(), "", 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 2 {
		t.Fatalf("got %d problems, want 2", len(problems))
	}

	p := problems[0]
	if p.Rank != 1 {
		t.Errorf("rank = %d, want 1", p.Rank)
	}
	if p.ID != "1" {
		t.Errorf("id = %q, want 1", p.ID)
	}
	if p.Title != "Two Sum" {
		t.Errorf("title = %q", p.Title)
	}
	if p.Slug != "two-sum" {
		t.Errorf("slug = %q", p.Slug)
	}
	if p.Difficulty != "Easy" {
		t.Errorf("difficulty = %q", p.Difficulty)
	}
	if p.Tags != "Array, Hash Table" {
		t.Errorf("tags = %q", p.Tags)
	}
	if p.URL != "https://leetcode.com/problems/two-sum/" {
		t.Errorf("url = %q", p.URL)
	}

	// Second problem: 4 tags should be capped at 3.
	p2 := problems[1]
	if p2.Rank != 2 {
		t.Errorf("rank = %d, want 2", p2.Rank)
	}
	tagCount := len(strings.Split(p2.Tags, ", "))
	if tagCount > 3 {
		t.Errorf("tags not capped: %q (count %d)", p2.Tags, tagCount)
	}
}

func TestProblemsDifficultyFilter(t *testing.T) {
	var gotBody string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = w.Write([]byte(mockProblemsResponse))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Problems(context.Background(), "Easy", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotBody, "Easy") {
		t.Errorf("request body %q does not contain difficulty filter", gotBody)
	}
}

func TestDailyParses(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockDailyResponse))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	d, err := c.Daily(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if d.Date != "2024-03-15" {
		t.Errorf("date = %q, want 2024-03-15", d.Date)
	}
	if d.ID != "1" {
		t.Errorf("id = %q, want 1", d.ID)
	}
	if d.Title != "Two Sum" {
		t.Errorf("title = %q", d.Title)
	}
	if d.Difficulty != "Easy" {
		t.Errorf("difficulty = %q", d.Difficulty)
	}
	if !strings.HasPrefix(d.URL, ts.URL) {
		t.Errorf("url = %q, want to start with test server URL", d.URL)
	}
}

func TestQuestionParses(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockQuestionResponse))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	q, err := c.Question(context.Background(), "two-sum")
	if err != nil {
		t.Fatal(err)
	}
	if q.ID != "1" {
		t.Errorf("id = %q, want 1", q.ID)
	}
	if strings.Contains(q.Content, "<") || strings.Contains(q.Content, ">") {
		t.Errorf("content still contains HTML tags: %q", q.Content)
	}
	if q.Examples == "" {
		t.Error("examples should not be empty")
	}
}

func TestQuestionNotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockQuestionNullResponse))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Question(context.Background(), "no-such-slug")
	if !errors.Is(err, leetcode.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestGraphQLError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockGraphQLErrorResponse))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Problems(context.Background(), "", 0, 10)
	if err == nil {
		t.Fatal("expected error from graphql errors array, got nil")
	}
	if !strings.Contains(err.Error(), "internal server error") {
		t.Errorf("error = %v, want 'internal server error'", err)
	}
}

func TestRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(mockProblemsResponse))
	}))
	defer ts.Close()

	cfg := leetcode.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := leetcode.NewClient(cfg)

	start := time.Now()
	_, err := c.Problems(context.Background(), "", 0, 2)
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
