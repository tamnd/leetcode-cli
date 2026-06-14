package leetcode_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tamnd/leetcode-cli/leetcode"
)

const mockRESTProblemsResponse = `{
  "user_name": "",
  "num_solved": 0,
  "num_total": 3,
  "stat_status_pairs": [
    {
      "stat": {
        "frontend_question_id": 3,
        "question__title": "Longest Substring Without Repeating Characters",
        "question__title_slug": "longest-substring-without-repeating-characters",
        "total_submitted": 10000,
        "total_acs": 5000
      },
      "difficulty": {"level": 2},
      "paid_only": false
    },
    {
      "stat": {
        "frontend_question_id": 2,
        "question__title": "Add Two Numbers",
        "question__title_slug": "add-two-numbers",
        "total_submitted": 8000,
        "total_acs": 3000
      },
      "difficulty": {"level": 2},
      "paid_only": false
    },
    {
      "stat": {
        "frontend_question_id": 1,
        "question__title": "Two Sum",
        "question__title_slug": "two-sum",
        "total_submitted": 20000,
        "total_acs": 10000
      },
      "difficulty": {"level": 1},
      "paid_only": false
    }
  ]
}`

func TestProblemsSendsUserAgent(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(mockRESTProblemsResponse))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.ProblemsREST(context.Background(), "", 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestProblemsParsesItems(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockRESTProblemsResponse))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	problems, err := c.ProblemsREST(context.Background(), "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 3 {
		t.Fatalf("got %d problems, want 3", len(problems))
	}

	// Sorted descending by ID: 3, 2, 1.
	p := problems[0]
	if p.ID != 3 {
		t.Errorf("first ID = %d, want 3 (newest first)", p.ID)
	}
	if p.Rank != 1 {
		t.Errorf("first rank = %d, want 1", p.Rank)
	}
	if p.Difficulty != "Medium" {
		t.Errorf("difficulty = %q, want Medium (level 2)", p.Difficulty)
	}
	if p.Submitted != 10000 {
		t.Errorf("submitted = %d, want 10000", p.Submitted)
	}
	if p.Accepted != 5000 {
		t.Errorf("accepted = %d, want 5000", p.Accepted)
	}
	if p.URL != "https://leetcode.com/problems/longest-substring-without-repeating-characters/" {
		t.Errorf("url = %q", p.URL)
	}

	// Last problem should be ID 1, difficulty Easy.
	last := problems[2]
	if last.ID != 1 {
		t.Errorf("last ID = %d, want 1", last.ID)
	}
	if last.Difficulty != "Easy" {
		t.Errorf("last difficulty = %q, want Easy (level 1)", last.Difficulty)
	}
}

func TestProblemsFilterByDifficulty(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockRESTProblemsResponse))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	// "medium" lowercase → should match difficulty "Medium" (case-insensitive).
	problems, err := c.ProblemsREST(context.Background(), "medium", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 2 {
		t.Fatalf("got %d problems, want 2 (Medium only)", len(problems))
	}
	for _, p := range problems {
		if p.Difficulty != "Medium" {
			t.Errorf("got difficulty %q, want Medium", p.Difficulty)
		}
	}
}

func TestProblemsLimit(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockRESTProblemsResponse))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	problems, err := c.ProblemsREST(context.Background(), "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 2 {
		t.Fatalf("got %d problems, want 2 (limit applied)", len(problems))
	}
}

func TestProblemsRESTRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(mockRESTProblemsResponse))
	}))
	defer ts.Close()

	cfg := leetcode.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := leetcode.NewClient(cfg)

	start := time.Now()
	_, err := c.ProblemsREST(context.Background(), "", 0)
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
