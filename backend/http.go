package main

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type errorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: code, Message: message})
}

func writeUpstreamError(w http.ResponseWriter, err error, fallback string) {
	var upstream *upstreamError
	if errors.As(err, &upstream) {
		switch upstream.Kind {
		case "not_found":
			writeError(w, http.StatusNotFound, "not_found", "story was not found")
		case "timeout":
			writeError(w, http.StatusGatewayTimeout, "upstream_timeout", fallback)
		case "invalid_input":
			writeError(w, http.StatusBadRequest, "invalid_input", "request was invalid")
		default:
			writeError(w, http.StatusBadGateway, "upstream_unavailable", fallback)
		}
		return
	}
	writeError(w, http.StatusBadGateway, "upstream_unavailable", fallback)
}

type tokenBucket struct {
	tokens float64
	last   time.Time
}

type rateLimiter struct {
	mu         sync.Mutex
	clients    map[string]tokenBucket
	perSecond  float64
	burst      float64
	maxClients int
}

func newRateLimiter(perMinute, burst int) *rateLimiter {
	return &rateLimiter{clients: make(map[string]tokenBucket), perSecond: float64(perMinute) / 60, burst: float64(burst), maxClients: 10000}
}

func (l *rateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, exists := l.clients[key]; !exists && len(l.clients) >= l.maxClients {
		var oldestKey string
		var oldest time.Time
		for candidate, bucket := range l.clients {
			if oldestKey == "" || bucket.last.Before(oldest) {
				oldestKey, oldest = candidate, bucket.last
			}
		}
		delete(l.clients, oldestKey)
	}
	b := l.clients[key]
	if b.last.IsZero() {
		b.tokens = l.burst
		b.last = now
	}
	b.tokens = minFloat(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.perSecond)
	b.last = now
	if b.tokens < 1 {
		l.clients[key] = b
		return false
	}
	b.tokens--
	l.clients[key] = b
	return true
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func requestClientKey(req *http.Request) string {
	remoteHost := req.RemoteAddr
	if host, _, err := net.SplitHostPort(req.RemoteAddr); err == nil {
		remoteHost = host
	}
	if ip := net.ParseIP(remoteHost); ip != nil && isTrustedProxy(ip) {
		if forwarded := strings.TrimSpace(strings.Split(req.Header.Get("X-Forwarded-For"), ",")[0]); forwarded != "" {
			if net.ParseIP(forwarded) != nil {
				return forwarded
			}
		}
	}
	return remoteHost
}

func isTrustedProxy(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()
}

func rateLimitMiddleware(l *rateLimiter, metric func()) func(http.Handler) http.Handler {
	return rateLimitMiddlewareKeyed(l, requestClientKey, metric)
}

// rateLimitMiddlewareKeyed is rateLimitMiddleware with the client key
// function pulled out, so a caller with different trust requirements (the
// admin login route; see adminLoginClientKey) can supply its own without
// changing requestClientKey or any other limiter's behaviour.
func rateLimitMiddlewareKeyed(l *rateLimiter, key func(*http.Request) string, metric func()) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if !l.allow(key(req), time.Now()) {
				log.Printf("event=rate_limit_reject")
				if metric != nil {
					metric()
				}
				w.Header().Set("Retry-After", "60")
				writeError(w, http.StatusTooManyRequests, "rate_limited", "too many requests; try again later")
				return
			}
			next.ServeHTTP(w, req)
		})
	}
}

type pollStatus struct {
	mu          sync.RWMutex
	LastSuccess time.Time `json:"last_success"`
	LastError   string    `json:"last_error,omitempty"`
	LastAttempt time.Time `json:"last_attempt"`
}

type pollStatusView struct {
	LastSuccess time.Time `json:"last_success"`
	LastError   string    `json:"last_error,omitempty"`
	LastAttempt time.Time `json:"last_attempt"`
}

func (s *pollStatus) markAttempt() {
	s.mu.Lock()
	s.LastAttempt = time.Now().UTC()
	s.mu.Unlock()
}

func (s *pollStatus) markSuccess(at time.Time) {
	s.mu.Lock()
	s.LastSuccess = at.UTC()
	s.LastError = ""
	s.mu.Unlock()
}

func (s *pollStatus) markFailure(err error) {
	s.mu.Lock()
	s.LastError = err.Error()
	s.mu.Unlock()
}

func (s *pollStatus) snapshot() pollStatusView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return pollStatusView{LastSuccess: s.LastSuccess, LastError: s.LastError, LastAttempt: s.LastAttempt}
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func readyHandler(status *pollStatus) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		snapshot := status.snapshot()
		if snapshot.LastSuccess.IsZero() {
			writeError(w, http.StatusServiceUnavailable, "not_ready", "poller has not completed a successful tick")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ready", "poll": snapshot})
	}
}
