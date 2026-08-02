package main

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"
)

type runtimeMetrics struct {
	requests         atomic.Int64
	responses        atomic.Int64
	requestErrors    atomic.Int64
	responses2xx     atomic.Int64
	responses4xx     atomic.Int64
	responses5xx     atomic.Int64
	rateLimitRejects atomic.Int64
	cacheHits        atomic.Int64
	cacheMisses      atomic.Int64
	cacheErrors      atomic.Int64
	staleResponses   atomic.Int64
	pollSuccess      atomic.Int64
	pollFailure      atomic.Int64
	snapshots        atomic.Int64
}

var metrics runtimeMetrics

type metricWriter struct {
	http.ResponseWriter
	status int
}

func (w *metricWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *metricWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(p)
}

func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()
		metrics.requests.Add(1)
		mw := &metricWriter{ResponseWriter: w}
		next.ServeHTTP(mw, req)
		elapsed := time.Since(start).Seconds() * 1000
		metrics.responses.Add(1)
		if mw.status == 0 {
			mw.status = http.StatusOK
		}
		switch {
		case mw.status >= 200 && mw.status < 300:
			metrics.responses2xx.Add(1)
		case mw.status >= 400 && mw.status < 500:
			metrics.responses4xx.Add(1)
		case mw.status >= 500:
			metrics.responses5xx.Add(1)
		}
		if mw.status >= 400 {
			metrics.requestErrors.Add(1)
		}
		// Track request in PostHog (sampled).
		clientIP := requestClientKey(req)
		trackBackendRequest(req.Method, req.URL.Path, mw.status, elapsed, clientIP)
	})
}

func metricsHandler(status *pollStatus) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		upstream := upstreamStatsValue()
		poll := status.snapshot()
		pollAge := -1.0
		if !poll.LastSuccess.IsZero() {
			pollAge = time.Since(poll.LastSuccess).Seconds()
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"requests":            metrics.requests.Load(),
			"responses":           metrics.responses.Load(),
			"request_errors":      metrics.requestErrors.Load(),
			"responses_2xx":       metrics.responses2xx.Load(),
			"responses_4xx":       metrics.responses4xx.Load(),
			"responses_5xx":       metrics.responses5xx.Load(),
			"rate_limit_rejects":  metrics.rateLimitRejects.Load(),
			"cache_hits":          metrics.cacheHits.Load(),
			"cache_misses":        metrics.cacheMisses.Load(),
			"cache_errors":        metrics.cacheErrors.Load(),
			"stale_responses":     metrics.staleResponses.Load(),
			"upstream_requests":   upstream.requests,
			"upstream_errors":     upstream.errors,
			"upstream_latency_ms": upstream.latencyMillis,
			"poll_success":        metrics.pollSuccess.Load(),
			"poll_failure":        metrics.pollFailure.Load(),
			"snapshot_count":      metrics.snapshots.Load(),
			"poll_age_seconds":    pollAge,
			"poll":                poll,
		})
	}
}

func upstreamStatsValue() struct{ requests, errors, latencyMillis int64 } {
	upstreamStats.Lock()
	defer upstreamStats.Unlock()
	return struct{ requests, errors, latencyMillis int64 }{upstreamStats.requests, upstreamStats.errors, upstreamStats.latencyMicros / 1000}
}
