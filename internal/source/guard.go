package source

import (
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"

	"golang.org/x/net/idna"
)

var (
	// ErrRefused refuses a URL that is not a public http(s) one (exit 7).
	ErrRefused = errors.New("address refused")
	// ErrNoFetch refuses a site whose terms forbid automated collection
	// (exit 7).
	ErrNoFetch = errors.New("the site's terms forbid automated collection")
)

// reserved are ranges netip counts as global unicast that are not public.
var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // carrier-grade NAT (RFC 6598)
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("fec0::/10"),
}

var (
	nat64    = netip.MustParsePrefix("64:ff9b::/96")
	sixToFor = netip.MustParsePrefix("2002::/16")
)

// publicAddr reports whether a is a public unicast address. IPv6 forms that
// carry an IPv4 address (mapped, NAT64, 6to4) are judged by that address.
func publicAddr(a netip.Addr) bool {
	a = a.Unmap().WithZone("")
	switch b := a.As16(); {
	case nat64.Contains(a):
		a = netip.AddrFrom4([4]byte(b[12:]))
	case sixToFor.Contains(a):
		a = netip.AddrFrom4([4]byte(b[2:6]))
	}
	return a.IsGlobalUnicast() && !a.IsPrivate() &&
		!slices.ContainsFunc(reserved, func(p netip.Prefix) bool { return p.Contains(a) })
}

func refused(host string) error {
	return fmt.Errorf("%w: %q is a private, loopback, link-local or local host", ErrRefused, host)
}

// CheckURL refuses, without any network use, what must never be requested: a
// scheme other than http and https, a noFetch domain (subdomains included),
// a non-public IP address and a name that only means something locally.
// Names are resolved by the client of NewClient.
func CheckURL(rawURL string, noFetch []string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("%w: not an http(s) URL", ErrRefused)
	}
	return checkURL(u, noFetch)
}

func checkURL(u *url.URL, noFetch []string) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: not an http(s) URL", ErrRefused)
	}
	host := hostName(u)
	if slices.ContainsFunc(noFetch, func(d string) bool { return host == d || strings.HasSuffix(host, "."+d) }) {
		return fmt.Errorf("%w: %s", ErrNoFetch, host)
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		if publicAddr(addr) {
			return nil
		}
		return refused(host)
	}
	if localName(host) || numericHost(host) {
		return refused(host)
	}
	return nil
}

// hostName is u's host as a client would send it: lower case, no final dot,
// and a non-ASCII name in the ASCII form (full-width digits become digits).
func hostName(u *url.URL) string {
	host := u.Hostname()
	if strings.IndexFunc(host, func(r rune) bool { return r > 127 }) >= 0 {
		if ascii, err := idna.Lookup.ToASCII(host); err == nil {
			host = ascii
		}
	}
	return strings.TrimSuffix(strings.ToLower(host), ".")
}

// localName is a single label, or a name under a suffix for local networks.
func localName(host string) bool {
	if !strings.Contains(host, ".") {
		return true
	}
	return slices.ContainsFunc([]string{".localhost", ".local", ".localdomain", ".internal", ".home.arpa"},
		func(s string) bool { return strings.HasSuffix(host, s) })
}

// numericHost catches the other spellings of an IPv4 address, such as
// 127.1 or 0x7f.0.0.1: a real name never ends in a number.
func numericHost(host string) bool {
	last := host[strings.LastIndexByte(host, '.')+1:]
	if hex, ok := strings.CutPrefix(last, "0x"); ok {
		return strings.Trim(hex, "0123456789abcdef") == ""
	}
	return last != "" && strings.Trim(last, "0123456789") == ""
}

// Guard is c with CheckURL applied before every request and, for a real
// *http.Client, before every redirect. The caller's client is not changed.
func Guard(c Doer, noFetch []string) Doer {
	g := guard{client: c, noFetch: noFetch}
	hc, ok := c.(*http.Client)
	if !ok {
		return g
	}
	cp := *hc
	next := hc.CheckRedirect
	cp.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if err := checkURL(req.URL, noFetch); err != nil {
			return err
		}
		if next != nil {
			return next(req, via)
		}
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		return nil
	}
	g.client = &cp
	return g
}

type guard struct {
	client  Doer
	noFetch []string
}

func (g guard) Do(req *http.Request) (*http.Response, error) {
	if err := checkURL(req.URL, g.noFetch); err != nil {
		return nil, err
	}
	return g.client.Do(req)
}
