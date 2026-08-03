package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	ph "github.com/posthog/posthog-go"
)

// defaultPostHogKey is the public project token (PostHog's auth model makes
// it safe to commit — see ADR-0008). POSTHOG_API_KEY overrides it;
// POSTHOG_ENABLED=false disables analytics entirely.
const defaultPostHogKey = "phc_uxeae3ZaTN8WMMSXmDvzzZYfuzjAA2hxvQgJekPw7h7p"

// phClient is the package-level PostHog client. It is nil when analytics
// is disabled (POSTHOG_ENABLED=false or client init failed).
var phClient ph.Client
var phOnce sync.Once
var phEnabled bool

// phSampleRate controls event sampling for high-frequency events (requests).
var phSampleRate = 0.1

func initPostHog() {
	phOnce.Do(func() {
		if os.Getenv("POSTHOG_ENABLED") == "false" {
			log.Printf("analytics: disabled (POSTHOG_ENABLED=false)")
			return
		}
		apiKey := os.Getenv("POSTHOG_API_KEY")
		if apiKey == "" {
			apiKey = defaultPostHogKey
		}
		host := os.Getenv("POSTHOG_HOST")
		if host == "" {
			host = "https://us.i.posthog.com"
		}
		if v := os.Getenv("POSTHOG_SAMPLE_RATE"); v != "" {
			if f, err := parseSampleRate(v); err == nil {
				phSampleRate = f
			}
		}
		disableGeo := true
		config := ph.Config{
			Endpoint: host,
			// Batch events for efficiency.
			Interval:     5 * time.Second,
			DisableGeoIP: &disableGeo,
		}
		client, err := ph.NewWithConfig(apiKey, config)
		if err != nil {
			log.Printf("analytics: init error: %v", err)
			return
		}
		phClient = client
		phEnabled = true
		log.Printf("analytics: enabled (host=%s, sample_rate=%.2f)", host, phSampleRate)
	})
}

func closePostHog() {
	if phClient != nil {
		phClient.Close()
	}
}

func parseSampleRate(s string) (float64, error) {
	var f float64
	if _, err := fmt.Sscanf(s, "%f", &f); err != nil {
		return 0, err
	}
	if f < 0 || f > 1 {
		return 0.1, nil
	}
	return f, nil
}

// isAnalyticsEnabled returns true when PostHog is initialized and ready.
func isAnalyticsEnabled() bool {
	return phEnabled && phClient != nil
}

// hashIP produces a one-way hash of the client IP for privacy-safe
// cardinality estimation.
func hashIP(ip string) string {
	h := sha256.Sum256([]byte(ip))
	return fmt.Sprintf("%x", h[:8]) // 16 hex chars, enough for uniqueness
}

// ── Event helpers ────────────────────────────────────────────────────

type phEvent struct {
	Event      string
	DistinctID string
	Properties map[string]any
}

func captureEvent(e phEvent) {
	if !isAnalyticsEnabled() {
		return
	}
	if e.DistinctID == "" {
		e.DistinctID = "backend"
	}
	if e.Properties == nil {
		e.Properties = make(map[string]any)
	}
	if err := phClient.Enqueue(ph.Capture{
		DistinctId: e.DistinctID,
		Event:      e.Event,
		Properties: e.Properties,
	}); err != nil {
		log.Printf("analytics: enqueue error: %v", err)
	}
}

// sampleEvent returns true for events that pass the sampling rate.
func sampleEvent() bool {
	return float64(time.Now().UnixNano()%1000)/1000 < phSampleRate
}

// ── Domain events ────────────────────────────────────────────────────

// TrackBackendRequest logs an HTTP request event (sampled).
func trackBackendRequest(method, path string, status int, durationMs float64, clientIP string) {
	if !sampleEvent() {
		return
	}
	captureEvent(phEvent{
		Event:      "backend_request",
		DistinctID: "backend",
		Properties: map[string]any{
			"method":      method,
			"path":        path,
			"status":      status,
			"duration_ms": durationMs,
			"client_ip":   hashIP(clientIP),
		},
	})
}

// TrackPollTick logs a poller completion event.
func trackPollTick(section string, storyCount int, durationMs float64, success bool) {
	captureEvent(phEvent{
		Event:      "backend_poll_tick",
		DistinctID: "backend",
		Properties: map[string]any{
			"section":     section,
			"story_count": storyCount,
			"duration_ms": durationMs,
			"success":     success,
		},
	})
}

// TrackCacheMiss logs a cache miss event.
func trackCacheMiss(cacheType string) {
	captureEvent(phEvent{
		Event:      "backend_cache_miss",
		DistinctID: "backend",
		Properties: map[string]any{
			"cache_type": cacheType,
		},
	})
}

// TrackRateLimit logs a rate-limit hit.
func trackRateLimit(endpoint string, clientIP string) {
	captureEvent(phEvent{
		Event:      "backend_rate_limit",
		DistinctID: "backend",
		Properties: map[string]any{
			"endpoint":  endpoint,
			"client_ip": hashIP(clientIP),
		},
	})
}

// TrackUpstreamError logs an upstream API error (Firebase, Algolia).
func trackUpstreamError(upstream, endpoint string, status int) {
	captureEvent(phEvent{
		Event:      "backend_upstream_error",
		DistinctID: "backend",
		Properties: map[string]any{
			"upstream": upstream,
			"endpoint": endpoint,
			"status":   status,
		},
	})
}
