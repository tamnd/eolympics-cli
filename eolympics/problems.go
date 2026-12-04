package eolympics

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// ListOpts holds optional filters for ListProblems.
type ListOpts struct {
	Limit      int
	Difficulty int    // 0 means no filter; 1-5 for specific level
	Search     string // keyword search on title
}

// ListProblems fetches up to opts.Limit problems from the public space,
// optionally filtered by difficulty and keyword.
func (c *Client) ListProblems(ctx context.Context, opts ListOpts) ([]Problem, error) {
	if opts.Limit <= 0 {
		opts.Limit = 20
	}

	var out []Problem
	pageNum := 1
	pageSize := 20
	if opts.Limit < pageSize {
		pageSize = opts.Limit
	}
	if pageSize > 100 {
		pageSize = 100
	}

	for len(out) < opts.Limit {
		batch, total, err := c.listPage(ctx, pageNum, pageSize, opts)
		if err != nil {
			return out, err
		}
		out = append(out, batch...)
		if len(out) >= total || len(batch) == 0 {
			break
		}
		pageNum++
	}
	if len(out) > opts.Limit {
		out = out[:opts.Limit]
	}
	return out, nil
}

func (c *Client) listPage(ctx context.Context, page, size int, opts ListOpts) ([]Problem, int, error) {
	u, err := url.Parse(c.cfg.APIBaseURL + "/problems")
	if err != nil {
		return nil, 0, err
	}
	q := u.Query()
	q.Set("size", strconv.Itoa(size))
	q.Set("page", strconv.Itoa(page))
	if opts.Difficulty > 0 {
		q.Set("difficulty", strconv.Itoa(opts.Difficulty))
	}
	if opts.Search != "" {
		q.Set("search", opts.Search)
	}
	u.RawQuery = q.Encode()

	var resp apiListResponse
	if err := c.getJSON(ctx, u.String(), &resp); err != nil {
		return nil, 0, err
	}

	out := make([]Problem, 0, len(resp.Items))
	for _, item := range resp.Items {
		if !item.Visible {
			continue
		}
		out = append(out, item.toProblem())
	}
	return out, resp.Total, nil
}

// GetProblem fetches a single problem by its ID (numeric string or integer string).
func (c *Client) GetProblem(ctx context.Context, id string) (*ProblemDetail, error) {
	rawURL := fmt.Sprintf("%s/problems/%s", c.cfg.APIBaseURL, id)
	var resp apiSingleResponse
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	if resp.Problem.ID == "" {
		return nil, ErrNotFound
	}
	detail := resp.Problem.toProblemDetail()
	// Override URL with the canonical web URL.
	detail.URL = fmt.Sprintf("https://eolymp.com/en/problems/%s", detail.ID)
	return &detail, nil
}

// Search is a shorthand for ListProblems with a keyword filter.
func (c *Client) Search(ctx context.Context, query string, limit int, difficulty int) ([]Problem, error) {
	return c.ListProblems(ctx, ListOpts{
		Limit:      limit,
		Difficulty: difficulty,
		Search:     query,
	})
}
