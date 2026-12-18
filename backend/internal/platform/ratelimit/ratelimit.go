// Package ratelimit limits how often one client can call an endpoint.
//
// It is an in-memory token bucket per key (usually the client IP). That is
// enough for one API server; a shared store (e.g. Redis) would be needed when
// running several servers.
package ratelimit

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/platform/httpx"
)

// Limiter hands out a token bucket per key.
type Limiter struct {
	mu      sync.Mutex
	every   time.Duration
	burst   int
	buckets map[string]*entry
	now     func() time.Time
}

type entry struct {
	lim  *rate.Limiter
	seen time.Time
}

// New allows `burst` requests at once, refilling one every `every`.
func New(every time.Duration, burst int) *Limiter {
	return &Limiter{every: every, burst: burst, buckets: map[string]*entry{}, now: time.Now}
}

// Allow reports whether the key may make a request now.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	e, ok := l.buckets[key]
	if !ok {
		// Drop idle buckets now and then so memory stays bounded.
		if len(l.buckets) > 10_000 {
			for k, v := range l.buckets {
				if now.Sub(v.seen) > 10*time.Minute {
					delete(l.buckets, k)
				}
			}
		}
		e = &entry{lim: rate.NewLimiter(rate.Every(l.every), l.burst)}
		l.buckets[key] = e
	}
	e.seen = now
	return e.lim.AllowN(now, 1)
}

// ByIP is middleware that limits each client IP. It relies on the RealIP
// middleware having set r.RemoteAddr.
func (l *Limiter) ByIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			ip = host
		}
		if !l.Allow(ip) {
			w.Header().Set("Retry-After", strconv.Itoa(int(l.every.Seconds())+1))
			httpx.Error(w, http.StatusTooManyRequests, "rate_limited", "Too many attempts. Please wait a moment and try again.")
			return
		}
		next.ServeHTTP(w, r)
	})
}
