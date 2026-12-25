package finding

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"

	"github.com/lamurian/caddie/internal/source"
)

// lookupIP resolves a host name; tests replace it.
var lookupIP = func(ctx context.Context, host string) ([]netip.Addr, error) {
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// sharedSpace is carrier-grade NAT (RFC 6598), private in practice.
var sharedSpace = netip.MustParsePrefix("100.64.0.0/10")

// guard refuses sources on private, loopback and link-local addresses and
// on no-fetch domains, before the first request and on every redirect. Names are resolved only
// for a real *http.Client; a fake Doer reaches no network. It does not pin
// the resolved address, so it cannot stop DNS rebinding.
type guard struct {
	client  source.Doer
	noFetch []string
	resolve bool
	refused error // set when a redirect was refused
}

func newGuard(c source.Doer, noFetch []string) *guard {
	g := &guard{client: c, noFetch: noFetch}
	hc, ok := c.(*http.Client)
	if !ok {
		return g
	}
	cp := *hc
	cp.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		if err := g.check(req.Context(), req.URL.String()); err != nil {
			g.refused = err
			return err
		}
		return nil
	}
	g.client, g.resolve = &cp, true
	return g
}

func (g *guard) check(ctx context.Context, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("%w: not an http(s) URL", ErrRefused)
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if slices.ContainsFunc(g.noFetch, func(d string) bool { return host == d || strings.HasSuffix(host, "."+d) }) {
		return fmt.Errorf("%w: %s: nothing stored; read the page yourself and paste what you need", ErrNoFetch, host)
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		return checkAddr(host, addr)
	}
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") || numericHost(host) {
		return fmt.Errorf("%w: %q is not a public host", ErrRefused, host)
	}
	if !g.resolve {
		return nil
	}
	// An unresolvable name is left to the request: behind a proxy it may
	// still load, and without one it fails.
	addrs, err := lookupIP(ctx, host)
	if err != nil {
		return nil
	}
	for _, addr := range addrs {
		if err := checkAddr(host, addr); err != nil {
			return err
		}
	}
	return nil
}

func checkAddr(host string, addr netip.Addr) error {
	a := addr.Unmap().WithZone("")
	if a.IsGlobalUnicast() && !a.IsPrivate() && !sharedSpace.Contains(a) {
		return nil
	}
	return fmt.Errorf("%w: %s is a private, loopback or link-local address", ErrRefused, host)
}

// numericHost catches the other spellings of an IPv4 address, such as
// 2130706433, 127.1 or 0x7f.0.0.1: a real name never ends in a number.
func numericHost(host string) bool {
	last := host[strings.LastIndexByte(host, '.')+1:]
	if hex, ok := strings.CutPrefix(last, "0x"); ok {
		return strings.Trim(hex, "0123456789abcdef") == ""
	}
	return last != "" && strings.Trim(last, "0123456789") == ""
}
