package finding

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"testing"
)

// A source on a no-fetch domain is never requested and nothing is stored.
func TestNoFetchRefusedWithoutRequest(t *testing.T) {
	for _, u := range []string{
		"https://example.org/about", "https://www.example.org/about",
		"https://Gateway.Example.ORG./jobs", "http://www.example.org:8080/",
	} {
		s := store(t, web{u: {200, budget}})
		s.NoFetch = []string{"example.org"}
		e := entry()
		e.Source = u
		_, err := s.Add(context.Background(), e)
		if !errors.Is(err, ErrNoFetch) || !strings.Contains(err.Error(), "read the page yourself") {
			t.Errorf("%s: got %v, want ErrNoFetch", u, err)
		}
		if names, _ := os.ReadDir(s.Dir); len(names) != 0 {
			t.Errorf("%s: wrote %v", u, names)
		}
	}
}

func TestNoFetchLeavesOtherDomains(t *testing.T) {
	s := store(t, web{budgetURL: {200, budget}})
	s.NoFetch = []string{"example.com", "ho.example.org"} // neither covers fho.example.org
	if _, err := s.Add(context.Background(), entry()); err != nil {
		t.Fatal(err)
	}
}

func TestNoFetchRefusedOnRedirect(t *testing.T) {
	old := lookupIP
	t.Cleanup(func() { lookupIP = old })
	lookupIP = func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.215.14")}, nil
	}
	requested := []string{}
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		requested = append(requested, r.URL.Host)
		return &http.Response{StatusCode: http.StatusFound, Request: r, Body: io.NopCloser(strings.NewReader("")),
			Header: http.Header{"Location": []string{"https://www.example.com/budget"}}}, nil
	})}
	s := Store{Dir: t.TempDir(), Client: client, Today: day, NoFetch: []string{"example.com"}}
	if _, err := s.Add(context.Background(), entry()); !errors.Is(err, ErrNoFetch) {
		t.Errorf("got %v, want ErrNoFetch", err)
	}
	if len(requested) != 1 || requested[0] != "fho.example.org" {
		t.Errorf("requested %v, want the first host only", requested)
	}
	if names, _ := os.ReadDir(s.Dir); len(names) != 0 {
		t.Errorf("wrote %v", names)
	}
}
