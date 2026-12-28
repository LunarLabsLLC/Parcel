package egress

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
)

func TestPublic(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]bool{
		"1.1.1.1": true, "52.216.0.1": true, "172.15.255.255": true, "172.32.0.1": true, "100.63.255.255": true, "100.128.0.1": true,
		"2606:4700::1111": true, "2a00:1450::1": true, "::ffff:1.1.1.1": true,

		"0.0.0.0": false, "0.1.2.3": false, "10.0.0.1": false, "127.0.0.1": false, "127.255.0.1": false, "169.254.169.254": false,
		"172.16.0.1": false, "172.31.255.255": false, "192.168.1.1": false, "100.64.0.1": false, "100.100.100.200": false,
		"168.63.129.16": false, "192.0.0.192": false, "192.0.2.1": false, "192.88.99.1": false, "198.18.0.1": false, "198.19.255.255": false,
		"198.51.100.1": false, "203.0.113.1": false, "224.0.0.1": false, "239.1.1.1": false, "240.0.0.1": false, "255.255.255.255": false,

		"::": false, "::1": false, "fe80::1": false, "fe80::1%eth0": false, "fc00::1": false, "fd00:ec2::254": false, "ff02::1": false,
		"::ffff:127.0.0.1": false, "::ffff:169.254.169.254": false, "::ffff:10.0.0.1": false, "::127.0.0.1": false,
		"64:ff9b::a9fe:a9fe": false, "64:ff9b:1::1": false, "2002:7f00:1::": false, "2001::1": false, "2001:db8::1": false, "3fff::1": false, "5f00::1": false,
	} {
		if got := Public(netip.MustParseAddr(address)); got != want {
			t.Errorf("Public(%s) = %t, want %t", address, got, want)
		}
	}
	if Public(netip.Addr{}) {
		t.Error("an invalid address is public")
	}
}

func fetch(t *testing.T, anyAddress bool, url string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	return NewClient(anyAddress).Do(req)
}

func TestConnectionsToInternalAddressesAreRefused(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	reached := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/target", http.StatusFound)
			return
		}
		_, _ = io.WriteString(w, "internal")
	}))
	defer server.Close()
	byName := strings.Replace(server.URL, "127.0.0.1", "localhost", 1)
	mapped := strings.Replace(server.URL, "127.0.0.1", "[::ffff:127.0.0.1]", 1)
	for _, url := range []string{server.URL, byName, mapped} {
		res, err := fetch(t, false, url)
		if err == nil {
			res.Body.Close()
		}
		if !errors.Is(err, ErrRefused) {
			t.Errorf("GET %s = %v", url, err)
		}
	}
	if reached {
		t.Fatal("a refused connection reached the server")
	}
	res, err := fetch(t, true, byName+"/redirect")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusFound {
		t.Errorf("a redirect was followed: %d", res.StatusCode)
	}
}

func nameserver(t *testing.T, answer func(ipv6 bool) netip.Addr) *net.Resolver {
	t.Helper()
	conn, err := new(net.ListenConfig).ListenPacket(t.Context(), "udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	go func() {
		packet := make([]byte, 512)
		for {
			n, from, err := conn.ReadFrom(packet)
			if err != nil {
				return
			}
			end := 12 + bytes.IndexByte(packet[12:n], 0) + 5
			address := answer(packet[end-3] == 28)
			reply := append([]byte{packet[0], packet[1], 0x81, 0x80, 0, 1, 0, 1, 0, 0, 0, 0}, packet[12:end]...)
			reply = append(reply, 0xc0, 12, 0, packet[end-3], 0, 1, 0, 0, 0, 0, 0, byte(address.BitLen()/8))
			_, _ = conn.WriteTo(append(reply, address.AsSlice()...), from)
		}
	}()
	return &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "udp", conn.LocalAddr().String())
	}}
}

func TestANameThatMovesToAnInternalAddressIsRefused(t *testing.T) {
	var reached atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached.Store(true) }))
	defer server.Close()
	var moved atomic.Bool
	system := net.DefaultResolver
	defer func() { net.DefaultResolver = system }()
	net.DefaultResolver = nameserver(t, func(ipv6 bool) netip.Addr {
		switch {
		case ipv6 && moved.Load():
			return netip.IPv6Loopback()
		case ipv6:
			return netip.MustParseAddr("2606:4700::1111")
		case moved.Load():
			return netip.MustParseAddr("127.0.0.1")
		}
		return netip.MustParseAddr("1.1.1.1")
	})
	before, err := net.DefaultResolver.LookupNetIP(t.Context(), "ip", "storage.example.com")
	if err != nil || len(before) != 2 || !Public(before[0]) || !Public(before[1]) {
		t.Fatalf("first lookup = %v %v", before, err)
	}
	moved.Store(true)
	url := strings.Replace(server.URL, "127.0.0.1", "storage.example.com", 1)
	res, err := fetch(t, false, url)
	if err == nil {
		res.Body.Close()
	}
	if !errors.Is(err, ErrRefused) || reached.Load() {
		t.Errorf("after the name moved: %v, reached the server: %t", err, reached.Load())
	}
	if res, err = fetch(t, true, url); err != nil || !reached.Load() {
		t.Fatalf("an operator approved this endpoint: %v", err)
	}
	res.Body.Close()
}

func TestBoundedClientTrustsListedOriginsOnly(t *testing.T) {
	t.Parallel()
	var reached atomic.Int64
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached.Add(1)
		_, _ = io.Copy(w, io.LimitReader(endless{}, maxAnswerBytes+int64(len(r.URL.Query().Get("over")))))
	})
	listed, other, secure := httptest.NewServer(handler), httptest.NewServer(handler), httptest.NewTLSServer(handler)
	defer listed.Close()
	defer other.Close()
	defer secure.Close()
	client := NewBoundedClient(Origins{listed.URL})
	get := func(url string) (int, error) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, strings.NewReader("x"))
		if err != nil {
			t.Fatal(err)
		}
		res, err := client.Do(req)
		if err != nil {
			return 0, err
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		return len(body), err
	}
	for _, url := range []string{other.URL, secure.URL, strings.Replace(listed.URL, "http://", "http://me@", 1), "ftp://example.com"} {
		if _, err := get(url); !errors.Is(err, ErrRefused) {
			t.Errorf("%s = %v", url, err)
		}
	}
	if reached.Load() != 0 {
		t.Fatal("a refused request reached a server")
	}
	if n, err := get(listed.URL); err != nil || n != maxAnswerBytes {
		t.Errorf("a listed origin = %d bytes, %v", n, err)
	}
	var tooLarge *http.MaxBytesError
	if n, err := get(listed.URL + "?over=x"); !errors.As(err, &tooLarge) || n > maxAnswerBytes {
		t.Errorf("a larger answer = %d bytes, %v", n, err)
	}
	if client.Timeout <= 0 {
		t.Error("an exchange can take forever")
	}
}

type endless struct{}

func (endless) Read(p []byte) (int, error) { return len(p), nil }

func TestNoOtherCodeOpensConnections(t *testing.T) {
	t.Parallel()
	opens := regexp.MustCompile(`http\.(DefaultClient|DefaultTransport|Client\{|Transport\{|Get\(|Head\(|Post\(|PostForm\()|net\.(Dial|Dialer\{)|tls\.Dial`)
	allowed := map[string]bool{
		"cmd/parcel-server/main.go":                 true,
		"internal/moderation/scan/clamav/clamav.go": true,
		"internal/platform/egress/egress.go":        true,
	}
	root := filepath.Join("..", "..", "..")
	searched := 0
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		searched++
		name, err := filepath.Rel(root, path)
		if opens.Match(raw) != allowed[filepath.ToSlash(name)] {
			t.Errorf("%s: only the listed files may open connections, and only to addresses from the configuration", name)
		}
		return err
	})
	if err != nil || searched < 50 {
		t.Fatalf("searched %d files: %v", searched, err)
	}
}
