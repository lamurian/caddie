package finding

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"
)

func TestRefusedAddresses(t *testing.T) {
	refused := []string{
		"http://127.0.0.1/", "http://localhost:8080/", "http://api.localhost./", "http://10.1.2.3/",
		"http://192.168.1.1/", "http://172.16.0.1/", "http://169.254.169.254/latest/", "http://100.64.0.1/",
		"http://0.0.0.0/", "http://[::1]/", "http://[fe80::1%25eth0]/", "http://[fd00::1]/",
		"http://[::ffff:127.0.0.1]/", "http://2130706433/", "http://127.1/", "http://0x7f.0.0.0x1/",
	}
	for _, u := range refused {
		e := entry()
		e.Source = u
		if _, err := store(t, web{u: {200, budget}}).Add(context.Background(), e); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: got %v, want ErrRefused", u, err)
		}
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// A real client resolves names and checks every redirect.
func TestRefusedByNameAndRedirect(t *testing.T) {
	old := lookupIP
	t.Cleanup(func() { lookupIP = old })
	lookupIP = func(_ context.Context, host string) ([]netip.Addr, error) {
		if host == "intranet.example.org" {
			return []netip.Addr{netip.MustParseAddr("192.168.0.9")}, nil
		}
		return []netip.Addr{netip.MustParseAddr("93.184.215.14")}, nil
	}
	requested := []string{}
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		requested = append(requested, r.URL.Host)
		return &http.Response{StatusCode: http.StatusFound, Request: r, Body: io.NopCloser(strings.NewReader("")),
			Header: http.Header{"Location": []string{"http://intranet.example.org/budget"}}}, nil
	})}
	for _, u := range []string{"http://intranet.example.org/", budgetURL} {
		s := Store{Dir: t.TempDir(), Client: client, Today: day}
		e := entry()
		e.Source = u
		if _, err := s.Add(context.Background(), e); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: got %v, want ErrRefused", u, err)
		}
	}
	if len(requested) != 1 || requested[0] != "fho.example.org" {
		t.Errorf("requested %v, want the public host only", requested)
	}
	if client.CheckRedirect != nil {
		t.Error("the caller's client was changed")
	}
}
