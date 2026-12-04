package eolympics

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they exercise the URI driver's pure string functions
// and the host wiring, which need no network. The HTTP behaviour is covered in
// eolympics_test.go.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "eolympics" {
		t.Errorf("Scheme = %q, want eolympics", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "eoly" {
		t.Errorf("Identity.Binary = %q, want eoly", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct{ in, typ, id string }{
		{"1", "problem", "1"},
		{"42", "problem", "42"},
		{"https://eolymp.com/en/problems/42", "problem", "42"},
		{"https://eolymp.com/en/problems/1234", "problem", "1234"},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if err != nil || typ != tc.typ || id != tc.id {
			t.Errorf("Classify(%q) = (%q, %q, %v), want (%q, %q, nil)",
				tc.in, typ, id, err, tc.typ, tc.id)
		}
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("problem", "42")
	want := "https://eolymp.com/en/problems/42"
	if err != nil || got != want {
		t.Errorf("Locate = (%q, %v), want (%q, nil)", got, err, want)
	}
}

// TestHostWiring mounts the driver in a kit Host and checks the round trip.
func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}

	p := &ProblemDetail{
		ID:    "1",
		Title: "Simple problem",
		URL:   "https://eolymp.com/en/problems/1",
	}
	u, err := h.Mint(p)
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}
	if want := "eolympics://problem/1"; u.String() != want {
		t.Errorf("Mint = %q, want %q", u.String(), want)
	}

	got, err := h.ResolveOn("eolympics", "42")
	if err != nil || got.String() != "eolympics://problem/42" {
		t.Errorf("ResolveOn = (%q, %v), want eolympics://problem/42", got.String(), err)
	}
}
