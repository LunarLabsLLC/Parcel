package egress

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"syscall"
	"time"
)

const (
	connectTimeout = 10 * time.Second
	answerTimeout  = 30 * time.Second
	idleTimeout    = time.Minute
	maxHeaderBytes = 64 << 10

	exchangeTimeout = 15 * time.Second
	maxAnswerBytes  = 1 << 20
)

var ErrRefused = errors.New("the address is not on the public internet")

var globalIPv6 = netip.MustParsePrefix("2000::/3")

var special = func() []netip.Prefix {
	var out []netip.Prefix
	for _, text := range []string{
		"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "168.63.129.16/32", "169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24",
		"192.0.2.0/24", "192.88.99.0/24", "192.168.0.0/16", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/3",
		"2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20",
	} {
		out = append(out, netip.MustParsePrefix(text))
	}
	return out
}()

func Public(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.Is6() && !globalIPv6.Contains(ip) {
		return false
	}
	return !slices.ContainsFunc(special, func(p netip.Prefix) bool { return p.Contains(ip) })
}

func NewClient(anyAddress bool) *http.Client {
	dialer := &net.Dialer{Timeout: connectTimeout, ControlContext: func(_ context.Context, _, address string, _ syscall.RawConn) error {
		if anyAddress {
			return nil
		}
		if to, err := netip.ParseAddrPort(address); err != nil || !Public(to.Addr()) {
			return ErrRefused
		}
		return nil
	}}
	return &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
				conn, err := dialer.DialContext(ctx, network, address)
				if err != nil {
					return nil, err
				}
				return idleConn{conn}, nil
			},
			TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12},
			TLSHandshakeTimeout:    connectTimeout,
			ResponseHeaderTimeout:  answerTimeout,
			IdleConnTimeout:        idleTimeout,
			MaxResponseHeaderBytes: maxHeaderBytes,
			DisableCompression:     true,
		},
	}
}

type Origins []string

func (o Origins) Has(u *url.URL) bool {
	return slices.Contains(o, u.Scheme+"://"+strings.ToLower(u.Host))
}

func (o Origins) Permit(u *url.URL) bool {
	return u.Host != "" && u.User == nil && (u.Scheme == "https" || o.Has(u))
}

type bounded struct {
	private                Origins
	publicOnly, anyAddress http.RoundTripper
}

func NewBoundedClient(private Origins) *http.Client {
	client := NewClient(false)
	client.Timeout = exchangeTimeout
	client.Transport = bounded{private: private, publicOnly: client.Transport, anyAddress: NewClient(true).Transport}
	return client
}

func (b bounded) RoundTrip(r *http.Request) (*http.Response, error) {
	if !b.private.Permit(r.URL) {
		if r.Body != nil {
			_ = r.Body.Close()
		}
		return nil, ErrRefused
	}
	next := b.publicOnly
	if b.private.Has(r.URL) {
		next = b.anyAddress
	}
	res, err := next.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	res.Body = http.MaxBytesReader(nil, res.Body, maxAnswerBytes)
	return res, nil
}

type idleConn struct{ net.Conn }

func (c idleConn) Read(p []byte) (int, error) {
	if err := c.SetReadDeadline(time.Now().Add(idleTimeout)); err != nil {
		return 0, err
	}
	return c.Conn.Read(p)
}
