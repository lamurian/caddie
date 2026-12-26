package source

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"
	"time"
)

// NewClient is the HTTP client every command uses. It refuses private,
// loopback and link-local targets: without a proxy, on the very address it
// is about to connect to (so a name cannot change between check and use,
// redirects included); with a proxy, which resolves names itself, on the
// target URL and on what the name resolves to here, if it does.
func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout,
		Transport: newTransport(http.ProxyFromEnvironment, net.DefaultResolver, publicAddr)}
}

type proxyFunc func(*http.Request) (*url.URL, error)

type transport struct {
	proxy    proxyFunc
	resolver *net.Resolver
	allow    func(netip.Addr) bool // publicAddr; tests replace it
	// direct connects to targets and checks each address; proxied only ever
	// connects to the proxy, whose own address may well be private.
	direct, proxied *http.Transport
}

func newTransport(proxy proxyFunc, resolver *net.Resolver, allow func(netip.Addr) bool) *transport {
	t := &transport{proxy: proxy, resolver: resolver, allow: allow}
	base := http.DefaultTransport.(*http.Transport)
	toProxy := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second, Resolver: resolver}
	toTarget := *toProxy
	toTarget.Control = t.control
	t.direct, t.proxied = base.Clone(), base.Clone()
	t.direct.Proxy, t.direct.DialContext = nil, toTarget.DialContext
	t.proxied.Proxy, t.proxied.DialContext = proxy, toProxy.DialContext
	return t
}

// control runs after name resolution, with the address about to be dialled.
func (t *transport) control(_, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil || !t.allow(ap.Addr()) {
		return refused(address)
	}
	return nil
}

// RoundTrip checks every request, so also every redirect.
func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	rt, err := t.route(req)
	if err != nil {
		if req.Body != nil {
			_ = req.Body.Close()
		}
		return nil, err
	}
	return rt.RoundTrip(req)
}

func (t *transport) route(req *http.Request) (http.RoundTripper, error) {
	if err := checkURL(req.URL, nil); err != nil {
		return nil, err
	}
	p, err := t.proxy(req)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return t.direct, nil
	}
	return t.proxied, t.checkName(req.Context(), hostName(req.URL))
}

// checkName refuses a name that resolves here to a non-public address. A
// name this machine cannot resolve is left to the proxy.
func (t *transport) checkName(ctx context.Context, host string) error {
	if _, err := netip.ParseAddr(host); err == nil {
		return nil // checkURL has judged it
	}
	addrs, err := t.resolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil
	}
	for _, a := range addrs {
		if !t.allow(a) {
			return refused(host)
		}
	}
	return nil
}
