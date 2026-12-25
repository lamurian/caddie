package finding

import (
	"context"
	"errors"
	"io"
	"net/http"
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

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// A redirect to a no-fetch domain or a private address is refused.
func TestRefusedOnRedirect(t *testing.T) {
	for target, want := range map[string]error{
		"https://www.example.com/budget": ErrNoFetch, "http://192.168.0.9/budget": ErrRefused,
	} {
		requested := []string{}
		client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			requested = append(requested, r.URL.Host)
			return &http.Response{StatusCode: http.StatusFound, Request: r,
				Body: io.NopCloser(strings.NewReader("")), Header: http.Header{"Location": []string{target}}}, nil
		})}
		s := Store{Dir: t.TempDir(), Client: client, Today: day, NoFetch: []string{"example.com"}}
		if _, err := s.Add(context.Background(), entry()); !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", target, err, want)
		}
		if len(requested) != 1 || requested[0] != "fho.example.org" {
			t.Errorf("requested %v, want the first host only", requested)
		}
		if names, _ := os.ReadDir(s.Dir); len(names) != 0 {
			t.Errorf("wrote %v", names)
		}
		if client.CheckRedirect != nil {
			t.Error("the caller's client was changed")
		}
	}
}

func TestRefusedAddresses(t *testing.T) {
	for _, u := range []string{"http://127.0.0.1/", "http://localhost:8080/", "http://[::1]/", "http://127.1/"} {
		e := entry()
		e.Source = u
		if _, err := store(t, web{u: {200, budget}}).Add(context.Background(), e); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: got %v, want ErrRefused", u, err)
		}
	}
}
