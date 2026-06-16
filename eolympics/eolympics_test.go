package eolympics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fixtureList builds a minimal list response with the given items.
func fixtureList(total int, items []map[string]any) []byte {
	b, _ := json.Marshal(map[string]any{"total": total, "items": items})
	return b
}

// fixtureSingle builds a single-problem response.
func fixtureSingle(problem map[string]any) []byte {
	b, _ := json.Marshal(map[string]any{"problem": problem})
	return b
}

// newTestClient wires a Client against the given handler.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	cfg := DefaultConfig()
	cfg.APIBaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 0
	return NewClient(cfg)
}

func TestGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.APIBaseURL = srv.URL
	cfg.Rate = 0
	c := NewClient(cfg)
	body, err := c.get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "ok" {
		t.Errorf("body = %q, want %q", body, "ok")
	}
}

func TestGetRetries(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("recovered"))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.APIBaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := NewClient(cfg)
	body, err := c.get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "recovered" {
		t.Errorf("body = %q after retries", body)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}

func TestListProblems(t *testing.T) {
	items := []map[string]any{
		{
			"id": "1", "number": 1, "title": "Simple problem",
			"difficulty": 1, "type": "PROGRAM", "visible": true,
			"acceptanceRate": 0.475, "submissionsCount": 270463,
			"constraints": map[string]any{"timeLimitMin": 1000, "memoryLimitMin": "134217728"},
			"languages": []string{"en", "ru"},
		},
		{
			"id": "2", "number": 2, "title": "Digits",
			"difficulty": 1, "type": "PROGRAM", "visible": true,
			"acceptanceRate": 0.321, "submissionsCount": 213519,
			"constraints": map[string]any{"timeLimitMin": 1000, "memoryLimitMin": "134217728"},
			"languages": []string{"en"},
		},
	}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(fixtureList(2, items))
	})

	problems, err := c.ListProblems(context.Background(), ListOpts{Limit: 5})
	if err != nil {
		t.Fatalf("ListProblems: %v", err)
	}
	if len(problems) != 2 {
		t.Fatalf("got %d problems, want 2", len(problems))
	}
	if problems[0].Title != "Simple problem" {
		t.Errorf("first title = %q, want %q", problems[0].Title, "Simple problem")
	}
	if problems[0].MemoryLimitMB != 128 {
		t.Errorf("memory limit = %d MB, want 128", problems[0].MemoryLimitMB)
	}
}

func TestListProblemsPassesDifficultyParam(t *testing.T) {
	gotDiff := ""
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotDiff = r.URL.Query().Get("difficulty")
		w.Header().Set("Content-Type", "application/json")
		w.Write(fixtureList(0, nil))
	})
	_, _ = c.ListProblems(context.Background(), ListOpts{Limit: 5, Difficulty: 1})
	if gotDiff != "1" {
		t.Errorf("difficulty param = %q, want %q", gotDiff, "1")
	}
}

func TestListProblemsPassesSearchParam(t *testing.T) {
	gotSearch := ""
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotSearch = r.URL.Query().Get("search")
		w.Header().Set("Content-Type", "application/json")
		w.Write(fixtureList(0, nil))
	})
	_, _ = c.ListProblems(context.Background(), ListOpts{Limit: 5, Search: "sort"})
	if gotSearch != "sort" {
		t.Errorf("search param = %q, want %q", gotSearch, "sort")
	}
}

func TestGetProblem(t *testing.T) {
	problem := map[string]any{
		"id": "1", "number": 1, "title": "Simple problem",
		"difficulty": 1, "type": "PROGRAM", "visible": true,
		"acceptanceRate": 0.475, "submissionsCount": 270463, "submissionsAccepted": 128551,
		"constraints": map[string]any{"timeLimitMin": 1000, "memoryLimitMin": "134217728"},
		"languages":   []string{"en", "ru", "uk"},
		"author":      "Test Author",
		"source":      "2005 Olympiad",
	}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(fixtureSingle(problem))
	})

	p, err := c.GetProblem(context.Background(), "1")
	if err != nil {
		t.Fatalf("GetProblem: %v", err)
	}
	if p.Title != "Simple problem" {
		t.Errorf("title = %q, want %q", p.Title, "Simple problem")
	}
	if p.Author != "Test Author" {
		t.Errorf("author = %q, want %q", p.Author, "Test Author")
	}
	if p.SubmissionsTotal != 270463 {
		t.Errorf("submissions total = %d, want 270463", p.SubmissionsTotal)
	}
	if p.URL != "https://eolymp.com/en/problems/1" {
		t.Errorf("url = %q, want canonical", p.URL)
	}
}

func TestGetProblemNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	_, err := c.GetProblem(context.Background(), "99999")
	if err == nil {
		t.Fatal("expected error for not-found problem, got nil")
	}
}

func TestSearch(t *testing.T) {
	gotSearch := ""
	items := []map[string]any{
		{
			"id": "7770", "number": 7770, "title": "Sorting",
			"difficulty": 1, "type": "PROGRAM", "visible": true,
			"acceptanceRate": 0.5, "submissionsCount": 1000,
			"constraints": map[string]any{"timeLimitMin": 1000, "memoryLimitMin": "67108864"},
		},
	}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotSearch = r.URL.Query().Get("search")
		w.Header().Set("Content-Type", "application/json")
		w.Write(fixtureList(1, items))
	})

	problems, err := c.Search(context.Background(), "sort", 10, 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if gotSearch != "sort" {
		t.Errorf("search param = %q, want %q", gotSearch, "sort")
	}
	if len(problems) != 1 || problems[0].Title != "Sorting" {
		t.Errorf("unexpected results: %v", problems)
	}
}

func TestParseDifficulty(t *testing.T) {
	cases := []struct {
		in   string
		want int
		err  bool
	}{
		{"", 0, false},
		{"any", 0, false},
		{"easy", 1, false},
		{"medium", 3, false},
		{"hard", 5, false},
		{"1", 1, false},
		{"5", 5, false},
		{"6", 0, true},
		{"invalid", 0, true},
	}
	for _, tc := range cases {
		got, err := ParseDifficulty(tc.in)
		if tc.err && err == nil {
			t.Errorf("ParseDifficulty(%q): expected error", tc.in)
		} else if !tc.err && err != nil {
			t.Errorf("ParseDifficulty(%q): unexpected error: %v", tc.in, err)
		} else if !tc.err && got != tc.want {
			t.Errorf("ParseDifficulty(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}
