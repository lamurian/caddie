package source

import (
	"errors"
	"net/netip"
	"testing"
)

func TestPublicAddr(t *testing.T) {
	for addr, want := range map[string]bool{
		"93.184.215.14": true, "2606:2800:21f::1": true, "::ffff:93.184.215.14": true,
		"64:ff9b::93.184.215.14": true, "2002:5db8:d70e::1": true,
		"127.0.0.1": false, "10.1.2.3": false, "172.16.0.1": false, "192.168.1.1": false,
		"169.254.169.254": false, "100.64.0.1": false, "0.0.0.0": false, "0.1.2.3": false,
		"224.0.0.1": false, "255.255.255.255": false, "240.0.0.1": false,
		"::": false, "::1": false, "fe80::1%eth0": false, "fd00::1": false, "ff02::1": false,
		"fec0::1": false, "::127.0.0.1": false, "::ffff:127.0.0.1": false, "::ffff:10.0.0.1": false,
		"::ffff:169.254.169.254": false, "::ffff:100.64.0.1": false,
		"64:ff9b::127.0.0.1": false, "64:ff9b:1::1": false, "2002:a00:1::1": false,
	} {
		if got := publicAddr(netip.MustParseAddr(addr)); got != want {
			t.Errorf("publicAddr(%s) = %v, want %v", addr, got, want)
		}
	}
}

func TestCheckURL(t *testing.T) {
	refusedURLs := []string{
		"ftp://example.org/", "file:///etc/passwd", "gopher://example.org/", "http://", "http://%zz/",
		"http://localhost:8080/", "http://api.localhost./", "http://intranet/", "http://db.internal/",
		"http://printer.local/", "http://nas.home.arpa/", "http://127.0.0.1/", "http://[::1]/",
		"http://[fe80::1%25eth0]/", "http://[::ffff:127.0.0.1]/", "http://2130706433/", "http://127.1/",
		"http://0x7f.0.0.0x1/", "http://１２７.0.0.1/", "http://user@10.0.0.1/",
	}
	for _, u := range refusedURLs {
		if err := CheckURL(u, nil); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: got %v, want ErrRefused", u, err)
		}
	}
	for _, u := range []string{"https://example.org/x", "http://93.184.215.14:8080/", "https://bücher.example/"} {
		if err := CheckURL(u, []string{"mckinsey.com"}); err != nil {
			t.Errorf("%s: %v", u, err)
		}
	}
	for _, u := range []string{"https://mckinsey.com/", "https://WWW.McKinsey.com./careers", "http://a.mckinsey.com:8/"} {
		if err := CheckURL(u, []string{"mckinsey.com"}); !errors.Is(err, ErrNoFetch) {
			t.Errorf("%s: got %v, want ErrNoFetch", u, err)
		}
	}
}

// A guarded fake is never asked for a refused URL.
func TestGuardFake(t *testing.T) {
	f := newFake(t, nil)
	g := Guard(f, []string{"example.org"})
	for u, want := range map[string]error{"https://example.org/a": ErrNoFetch, "http://10.0.0.1/": ErrRefused} {
		_, _, err := GetDocument(t.Context(), g, u)
		if !errors.Is(err, want) || !errors.Is(err, ErrFetch) {
			t.Errorf("%s: got %v, want %v", u, err, want)
		}
	}
	if len(f.calls) != 0 {
		t.Errorf("requested %v", f.calls)
	}
}
