package eolympics

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// init registers the Domain so a blank import in a multi-domain host enables
// the eolympics:// driver.
func init() { kit.Register(Domain{}) }

// Domain is the eolymp.com driver.
type Domain struct{}

// Info describes the scheme, hosts, and identity for the kit framework.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "eolympics",
		Hosts:  []string{Host, "www.eolymp.com", "api.eolymp.com"},
		Identity: kit.Identity{
			Binary: "eoly",
			Short:  "Read public eolymp.com problems and contests",
			Long: `eoly reads the public eolymp.com problem archive over HTTPS.

No API key required. The public space (00000000-0000-0000-0000-000000000000)
hosts 9000+ competitive programming problems from European olympiads.

Quick start:
  eoly list                       list problems (default 30)
  eoly list --difficulty easy     easy problems only
  eoly list --search "sort" -n 5  search for sorting problems
  eoly problem 1                  fetch problem #1
  eoly search "graph" -n 10       search for graph problems`,
			Site: Host,
			Repo: "https://github.com/tamnd/eolympics-cli",
		},
	}
}

// Register installs the client factory and all operations onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name:    "list",
		Group:   "problems",
		List:    true,
		Summary: "List problems from the public archive",
	}, listProblems)

	kit.Handle(app, kit.OpMeta{
		Name:     "problem",
		Group:    "problems",
		Single:   true,
		Resolver: true,
		URIType:  "problem",
		Summary:  "Fetch a single problem by ID",
		Args:     []kit.Arg{{Name: "id", Help: "problem id (numeric)"}},
	}, getProblem)

	kit.Handle(app, kit.OpMeta{
		Name:    "search",
		Group:   "problems",
		List:    true,
		Summary: "Search problems by keyword",
		Args:    []kit.Arg{{Name: "query", Help: "keyword to search"}},
	}, searchProblems)
}

// newClient builds a Client from the kit-resolved Config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type listInput struct {
	Limit      int     `kit:"flag,inherit" help:"max problems" default:"30"`
	Difficulty string  `kit:"flag" help:"difficulty: easy|medium|hard or 1-5" short:"d"`
	Search     string  `kit:"flag" help:"keyword filter on title" short:"s"`
	Client     *Client `kit:"inject"`
}

type problemInput struct {
	ID     string  `kit:"arg" help:"problem id (numeric)"`
	Client *Client `kit:"inject"`
}

type searchInput struct {
	Query      string  `kit:"arg" help:"keyword to search"`
	Limit      int     `kit:"flag,inherit" help:"max results" default:"20"`
	Difficulty string  `kit:"flag" help:"difficulty: easy|medium|hard or 1-5" short:"d"`
	Client     *Client `kit:"inject"`
}

// --- handlers ---

func listProblems(ctx context.Context, in listInput, emit func(Problem) error) error {
	diff, err := ParseDifficulty(in.Difficulty)
	if err != nil {
		return errs.Usage("%s", err.Error())
	}
	problems, err := in.Client.ListProblems(ctx, ListOpts{
		Limit:      in.Limit,
		Difficulty: diff,
		Search:     in.Search,
	})
	if err != nil {
		return mapErr(err)
	}
	if len(problems) == 0 {
		return errs.NotFound("no problems found")
	}
	for _, p := range problems {
		if err := emit(p); err != nil {
			return err
		}
	}
	return nil
}

func getProblem(ctx context.Context, in problemInput, emit func(*ProblemDetail) error) error {
	p, err := in.Client.GetProblem(ctx, in.ID)
	if err != nil {
		return mapErr(err)
	}
	return emit(p)
}

func searchProblems(ctx context.Context, in searchInput, emit func(Problem) error) error {
	diff, err := ParseDifficulty(in.Difficulty)
	if err != nil {
		return errs.Usage("%s", err.Error())
	}
	problems, err := in.Client.Search(ctx, in.Query, in.Limit, diff)
	if err != nil {
		return mapErr(err)
	}
	if len(problems) == 0 {
		return errs.NotFound("no problems found for %q", in.Query)
	}
	for _, p := range problems {
		if err := emit(p); err != nil {
			return err
		}
	}
	return nil
}

// --- Resolver ---

// Classify turns any accepted input into the canonical (uriType, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", "", errs.Usage("eolympics: empty input")
	}
	// Full URL: https://eolymp.com/en/problems/42
	if u, err := url.Parse(input); err == nil && (u.Scheme == "http" || u.Scheme == "https") {
		segs := strings.Split(strings.Trim(u.Path, "/"), "/")
		for i, s := range segs {
			if s == "problems" && i+1 < len(segs) {
				return "problem", segs[i+1], nil
			}
		}
		return "", "", errs.Usage("eolympics: could not extract problem id from URL: %q", input)
	}
	// Bare numeric or string id
	return "problem", input, nil
}

// Locate returns the canonical web URL for a (uriType, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "problem":
		return fmt.Sprintf("https://eolymp.com/en/problems/%s", id), nil
	}
	return "", errs.Usage("eolympics has no resource type %q", uriType)
}

// mapErr converts library errors into kit error kinds with appropriate exit codes.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrNotFound) {
		return errs.NotFound("%s", err.Error())
	}
	if errors.Is(err, ErrRateLimited) {
		return errs.RateLimited("%s", err.Error())
	}
	return err
}
