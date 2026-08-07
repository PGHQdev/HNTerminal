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
		log.Printf("analytics: enabled (host=%s)", host)
	})
}

func closePostHog() {
	if phClient != nil {
		phClient.Close()
	}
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
	// Personless events: keep ops events out of the Persons/activity view.
	e.Properties["$process_person_profile"] = false
	if err := phClient.Enqueue(ph.Capture{
		DistinctId: e.DistinctID,
		Event:      e.Event,
		Properties: e.Properties,
	}); err != nil {
		log.Printf("analytics: enqueue error: %v", err)
	}
}

// ── Domain events ────────────────────────────────────────────────────

// TrackPollFailure logs a failed poller tick. Successful ticks are counted
// in /internal/metrics only.
func trackPollFailure(section string, storyCount int, durationMs float64) {
	captureEvent(phEvent{
		Event:      "backend_poll_tick",
		DistinctID: "backend",
		Properties: map[string]any{
			"section":     section,
			"story_count": storyCount,
			"duration_ms": durationMs,
			"success":     false,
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
