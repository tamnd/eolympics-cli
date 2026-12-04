package eolympics

import (
	"fmt"
	"strconv"
	"strings"
)

// Problem is a record from the list problems endpoint.
type Problem struct {
	ID             string   `json:"id"`
	Number         int      `json:"number"`
	Title          string   `json:"title"`
	Difficulty     int      `json:"difficulty"`
	Type           string   `json:"type"`
	AcceptanceRate float64  `json:"acceptance_rate"`
	Submissions    int      `json:"submissions"`
	TimeLimitMs    int      `json:"time_limit_ms"`
	MemoryLimitMB  int      `json:"memory_limit_mb"`
	Languages      []string `json:"languages"`
}

// ProblemDetail is a single problem with all available fields.
type ProblemDetail struct {
	ID                  string   `json:"id"`
	Number              int      `json:"number"`
	Title               string   `json:"title"`
	Difficulty          int      `json:"difficulty"`
	Type                string   `json:"type"`
	AcceptanceRate      float64  `json:"acceptance_rate"`
	SubmissionsTotal    int      `json:"submissions_total"`
	SubmissionsAccepted int      `json:"submissions_accepted"`
	TimeLimitMs         int      `json:"time_limit_ms"`
	MemoryLimitMB       int      `json:"memory_limit_mb"`
	Languages           []string `json:"languages"`
	Author              string   `json:"author"`
	Source              string   `json:"source"`
	URL                 string   `json:"url"`
}

// --- raw API types ---

type apiConstraints struct {
	TimeLimitMin   int    `json:"timeLimitMin"`
	TimeLimitMax   int    `json:"timeLimitMax"`
	CPULimitMin    int    `json:"cpuLimitMin"`
	CPULimitMax    int    `json:"cpuLimitMax"`
	MemoryLimitMin string `json:"memoryLimitMin"`
	MemoryLimitMax string `json:"memoryLimitMax"`
}

type apiProblem struct {
	ID                  string         `json:"id"`
	Number              int            `json:"number"`
	Type                string         `json:"type"`
	Visible             bool           `json:"visible"`
	Language            string         `json:"language"`
	Title               string         `json:"title"`
	Difficulty          int            `json:"difficulty"`
	AcceptanceRate      float64        `json:"acceptanceRate"`
	SubmissionsCount    int            `json:"submissionsCount"`
	SubmissionsAccepted int            `json:"submissionsAccepted"`
	Constraints         apiConstraints `json:"constraints"`
	Languages           []string       `json:"languages"`
	Author              string         `json:"author"`
	Source              string         `json:"source"`
	URL                 string         `json:"url"`
}

type apiListResponse struct {
	Total int          `json:"total"`
	Items []apiProblem `json:"items"`
}

type apiSingleResponse struct {
	Problem apiProblem `json:"problem"`
}

// toTimeLimitMs extracts the time limit in milliseconds.
func (c apiConstraints) toTimeLimitMs() int {
	if c.TimeLimitMin > 0 {
		return c.TimeLimitMin
	}
	return c.CPULimitMin
}

// toMemoryMB converts the memory limit string (bytes) to MB.
func (c apiConstraints) toMemoryMB() int {
	raw := c.MemoryLimitMin
	if raw == "" {
		raw = c.MemoryLimitMax
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n == 0 {
		return 0
	}
	return int(n / (1024 * 1024))
}

// toProblem converts an api item to the public Problem type.
func (a apiProblem) toProblem() Problem {
	return Problem{
		ID:             a.ID,
		Number:         a.Number,
		Title:          a.Title,
		Difficulty:     a.Difficulty,
		Type:           a.Type,
		AcceptanceRate: a.AcceptanceRate,
		Submissions:    a.SubmissionsCount,
		TimeLimitMs:    a.Constraints.toTimeLimitMs(),
		MemoryLimitMB:  a.Constraints.toMemoryMB(),
		Languages:      a.Languages,
	}
}

// toProblemDetail converts an api item to the public ProblemDetail type.
func (a apiProblem) toProblemDetail() ProblemDetail {
	u := a.URL
	if u == "" {
		u = fmt.Sprintf("https://eolymp.com/en/problems/%s", a.ID)
	}
	return ProblemDetail{
		ID:                  a.ID,
		Number:              a.Number,
		Title:               a.Title,
		Difficulty:          a.Difficulty,
		Type:                a.Type,
		AcceptanceRate:      a.AcceptanceRate,
		SubmissionsTotal:    a.SubmissionsCount,
		SubmissionsAccepted: a.SubmissionsAccepted,
		TimeLimitMs:         a.Constraints.toTimeLimitMs(),
		MemoryLimitMB:       a.Constraints.toMemoryMB(),
		Languages:           a.Languages,
		Author:              a.Author,
		Source:              a.Source,
		URL:                 u,
	}
}

// DifficultyLabel converts a numeric difficulty to a human label.
func DifficultyLabel(d int) string {
	switch d {
	case 1:
		return "easy"
	case 2:
		return "easy-medium"
	case 3:
		return "medium"
	case 4:
		return "hard"
	case 5:
		return "very-hard"
	}
	return strconv.Itoa(d)
}

// ParseDifficulty converts a human label or raw int string to the API value.
// Returns 0 for "any" or empty (no filter). Returns an error for invalid values.
func ParseDifficulty(s string) (int, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "any":
		return 0, nil
	case "easy":
		return 1, nil
	case "medium":
		return 3, nil
	case "hard":
		return 5, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 1 || n > 5 {
		return 0, fmt.Errorf("difficulty must be easy|medium|hard or 1-5, got %q", s)
	}
	return n, nil
}
