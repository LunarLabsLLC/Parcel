package ratelimit

import (
	"crypto/sha256"
	"net/netip"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	idleAfter  = 10 * time.Minute
	maxTracked = 100_000
)

type Limiter struct {
	mu        sync.Mutex
	perSecond rate.Limit
	burst     int
	refill    time.Duration
	tracked   map[[sha256.Size]byte]*bucket
	nextSweep time.Time
}

type bucket struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func New(perSecond float64, burst int) *Limiter {
	refill := time.Duration(float64(burst) / perSecond * float64(time.Second))
	return &Limiter{perSecond: rate.Limit(perSecond), burst: burst, refill: max(refill, idleAfter), tracked: map[[sha256.Size]byte]*bucket{}}
}

func (l *Limiter) Allow(key string, now time.Time) (retryAfter time.Duration, ok bool) {
	id := sha256.Sum256([]byte(key))
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweep(now)
	b, found := l.tracked[id]
	if !found {
		b = &bucket{limiter: rate.NewLimiter(l.perSecond, l.burst)}
		l.tracked[id] = b
	}
	b.lastSeen = now
	reservation := b.limiter.ReserveN(now, 1)
	if delay := reservation.DelayFrom(now); delay > 0 {
		reservation.CancelAt(now)
		return delay, false
	}
	return 0, true
}

func (l *Limiter) sweep(now time.Time) {
	if now.Before(l.nextSweep) && len(l.tracked) < maxTracked {
		return
	}
	l.nextSweep = now.Add(time.Minute)
	for id, b := range l.tracked {
		if now.Sub(b.lastSeen) > l.refill {
			delete(l.tracked, id)
		}
	}
	if len(l.tracked) >= maxTracked {
		clear(l.tracked)
	}
}

func ClientKey(ip netip.Addr) string {
	ip = ip.Unmap()
	if ip.Is6() {
		if prefix, err := ip.Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return ip.String()
}
