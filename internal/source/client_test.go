package source

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// fakeDNS resolves the names in hosts to their IPv4 address and no others,
// without any network.
func fakeDNS(hosts map[string]string) *net.Resolver {
	return &net.Resolver{PreferGo: true, Dial: func(context.Context, string, string) (net.Conn, error) {
		client, server := net.Pipe()
		go serveDNS(server, hosts)
		return client, nil
	}}
}

// serveDNS answers length-prefixed (TCP framed) queries.
func serveDNS(c net.Conn, hosts map[string]string) {
	defer func() { _ = c.Close() }()
	for {
		var size uint16
		if binary.Read(c, binary.BigEndian, &size) != nil {
			return
		}
		query := make([]byte, size)
		var m dnsmessage.Message
		if _, err := io.ReadFull(c, query); err != nil || m.Unpack(query) != nil {
			return
		}
		out := answer(m, hosts)
		if _, err := c.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(out))), out...)); err != nil {
			return
		}
	}
}

func answer(m dnsmessage.Message, hosts map[string]string) []byte {
	q := m.Questions[0]
	m.Response, m.Additionals = true, nil
	ip, ok := hosts[strings.TrimSuffix(q.Name.String(), ".")]
	switch {
	case !ok:
		m.RCode = dnsmessage.RCodeNameError
	case q.Type == dnsmessage.TypeA:
		m.Answers = []dnsmessage.Resource{{
			Header: dnsmessage.ResourceHeader{Name: q.Name, Type: q.Type, Class: q.Class, TTL: 60},
			Body:   &dnsmessage.AResource{A: netip.MustParseAddr(ip).As4()},
		}}
	}
	out, _ := m.Pack()
	return out
}

// recorder redirects /go?to=… and records every request it receives.
type recorder struct {
	mu   sync.Mutex
	seen []string
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	r.seen = append(r.seen, req.Host+req.URL.Path)
	r.mu.Unlock()
	if to := req.URL.Query().Get("to"); to != "" {
		http.Redirect(w, req, to, http.StatusFound)
		return
	}
	_, _ = io.WriteString(w, "ok")
}

func get1(t *testing.T, tr *transport, u string) error {
	t.Helper()
	c := Guard(&http.Client{Timeout: 5 * time.Second, Transport: tr}, nil)
	_, _, err := GetDocument(context.Background(), c, u)
	return err
}

var dnsNames = map[string]string{
	"public.example.org": "127.0.0.1", "intranet.example.org": "10.0.0.5", "other.example.org": "93.184.215.14",
}

func noProxy(*http.Request) (*url.URL, error) { return nil, nil }

// Without a proxy the address actually dialled is checked, on every hop.
func TestDirectChecksDialledAddress(t *testing.T) {
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	public := "http://public.example.org:" + port

	if err := get1(t, newTransport(noProxy, fakeDNS(dnsNames), publicAddr), public+"/"); !errors.Is(err, ErrRefused) {
		t.Errorf("a name resolving to loopback: got %v", err)
	}
	if len(rec.seen) != 0 {
		t.Fatalf("connected: %v", rec.seen)
	}
	// Let the test server stand for a public address.
	tr := newTransport(noProxy, fakeDNS(dnsNames), func(a netip.Addr) bool {
		return a.String() == "127.0.0.1" || publicAddr(a)
	})
	if err := get1(t, tr, public+"/"); err != nil {
		t.Fatalf("public name: %v", err)
	}
	for _, to := range []string{"http://intranet.example.org:" + port + "/x", "http://127.0.0.1:" + port + "/x",
		"http://[::1]:" + port + "/x", "ftp://other.example.org/x"} {
		if err := get1(t, tr, public+"/go?to="+url.QueryEscape(to)); !errors.Is(err, ErrRefused) {
			t.Errorf("redirect to %s: got %v", to, err)
		}
	}
	if strings.Contains(strings.Join(rec.seen, " "), "/x") {
		t.Errorf("a refused redirect was followed: %v", rec.seen)
	}
}

// NewClient refuses a loopback server outright.
func TestNewClientRefusesLoopback(t *testing.T) {
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()
	_, _, err := GetDocument(context.Background(), NewClient(time.Second), srv.URL)
	if !errors.Is(err, ErrRefused) || len(rec.seen) != 0 {
		t.Errorf("got %v, requests %v", err, rec.seen)
	}
}

// Behind a proxy on a private address the proxy is reached, but the target
// is checked before it is asked, redirects included.
func TestProxyChecksTarget(t *testing.T) {
	rec := &recorder{}
	proxy := httptest.NewServer(rec)
	defer proxy.Close()
	u, _ := url.Parse(proxy.URL)
	tr := newTransport(http.ProxyURL(u), fakeDNS(dnsNames), publicAddr)

	for _, ok := range []string{"http://other.example.org/a", "http://unresolvable.example.org/b"} {
		if err := get1(t, tr, ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	redirect := "http://other.example.org/go?to=" + url.QueryEscape("http://intranet.example.org/y")
	for _, bad := range []string{"http://intranet.example.org/c", "http://public.example.org/d",
		"http://10.0.0.1/e", "http://[::ffff:127.0.0.1]/f", redirect} {
		if err := get1(t, tr, bad); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: got %v, want ErrRefused", bad, err)
		}
	}
	want := "other.example.org/a unresolvable.example.org/b other.example.org/go"
	if got := strings.Join(rec.seen, " "); got != want {
		t.Errorf("proxy saw %q, want %q", got, want)
	}
}
