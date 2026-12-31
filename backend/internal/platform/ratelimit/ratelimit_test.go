package ratelimit

import (
	"net/netip"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	l := New(1, 2)
	now := time.Unix(1_800_000_000, 0)
	for i := range 2 {
		if _, ok := l.Allow("a", now); !ok {
			t.Fatalf("request %d inside the burst was refused", i)
		}
	}
	wait, ok := l.Allow("a", now)
	if ok || wait <= 0 || wait > time.Second {
		t.Fatalf("third request: ok=%v wait=%v", ok, wait)
	}
	if _, ok := l.Allow("b", now); !ok {
		t.Error("another client was limited")
	}
	if _, ok := l.Allow("a", now.Add(time.Second)); !ok {
		t.Error("the limit did not recover after a second")
	}
	l.Allow("c", now.Add(time.Hour))
	if len(l.tracked) != 1 {
		t.Errorf("%d clients tracked after an idle hour, want 1", len(l.tracked))
	}
}

func TestSlowLimitsAreRemembered(t *testing.T) {
	l := New(1.0/3600, 1)
	now := time.Unix(1_800_000_000, 0)
	l.Allow("a", now)
	for minutes := 12; minutes < 60; minutes += 12 {
		if _, ok := l.Allow("a", now.Add(time.Duration(minutes)*time.Minute)); ok {
			t.Errorf("a second event after %d minutes", minutes)
		}
	}
	if _, ok := l.Allow("a", now.Add(time.Hour+time.Second)); !ok {
		t.Error("no event after an hour")
	}
}

func TestLongKeysDoNotStayInMemory(t *testing.T) {
	inUse := func() int64 {
		runtime.GC()
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		return int64(stats.HeapAlloc)
	}
	l, long := New(1, 1), strings.Repeat("a", 1<<20)
	before := inUse()
	for i := range 64 {
		l.Allow(long+strconv.Itoa(i), time.Unix(1_800_000_000, 0))
	}
	if grown := inUse() - before; grown > 4<<20 {
		t.Errorf("64 keys of 1 MiB take %d bytes", grown)
	}
	if len(l.tracked) != 64 {
		t.Errorf("%d keys tracked, want 64", len(l.tracked))
	}
}

func TestClientKeyGroupsIPv6Networks(t *testing.T) {
	key := func(s string) string { return ClientKey(netip.MustParseAddr(s)) }
	if key("2001:db8:1:2::1") != key("2001:db8:1:2:ffff::9") {
		t.Error("addresses in one /64 must share a limit")
	}
	if key("2001:db8:1:2::1") == key("2001:db8:1:3::1") {
		t.Error("different /64 networks must not share a limit")
	}
	if key("::ffff:192.0.2.1") != key("192.0.2.1") {
		t.Error("mapped IPv4 must equal IPv4")
	}
}
