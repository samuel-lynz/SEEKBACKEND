package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type tokenLimiter struct {
	mu     sync.Mutex
	rate   float64
	burst  int
	tokens float64
	last   time.Time
}

func newTokenLimiter(r float64, burst int) *tokenLimiter {
	return &tokenLimiter{rate: r, burst: burst, tokens: float64(burst), last: time.Now()}
}

func (l *tokenLimiter) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	l.tokens += now.Sub(l.last).Seconds() * l.rate
	if l.tokens > float64(l.burst) {
		l.tokens = float64(l.burst)
	}
	l.last = now
	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}

type IPRateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	rate     float64
	burst    int
}

type visitor struct {
	limiter  *tokenLimiter
	lastSeen time.Time
}

// NewIPRateLimiter creates an IP rate limiter with specified rate (events per second) and burst allowance.
func NewIPRateLimiter(r float64, burst int) *IPRateLimiter {
	limiter := &IPRateLimiter{
		visitors: make(map[string]*visitor),
		rate:     r,
		burst:    burst,
	}

	// Background worker to purge inactive visitor IPs every 3 minutes
	go limiter.cleanupVisitors()
	return limiter
}

func (i *IPRateLimiter) addVisitor(ip string) *tokenLimiter {
	i.mu.Lock()
	defer i.mu.Unlock()

	if v, exists := i.visitors[ip]; exists {
		v.lastSeen = time.Now()
		return v.limiter
	}

	limiter := newTokenLimiter(i.rate, i.burst)
	i.visitors[ip] = &visitor{limiter: limiter, lastSeen: time.Now()}
	return limiter
}

func (i *IPRateLimiter) cleanupVisitors() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		i.mu.Lock()
		for ip, v := range i.visitors {
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(i.visitors, ip)
			}
		}
		i.mu.Unlock()
	}
}

// RateLimit returns an http middleware that restricts requests exceeding the rate threshold.
func RateLimit(limiter *IPRateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}

			visitorLimiter := limiter.addVisitor(ip)
			if !visitorLimiter.Allow() {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"rate limit exceeded; please try again later"}`))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
