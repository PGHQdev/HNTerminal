package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/sync/singleflight"
)

var faviconFlights singleflight.Group

var faviconBase = "https://www.google.com/s2/favicons"

const faviconSize = "32"

const maxFaviconBytes = 64 << 10

// One section page is pageSize stories, so a first-time visitor in a dense
// layout can request that many distinct domains in one paint. A burst below
// that hands blank icons to exactly the readers seeing the grid for the first
// time. Upstream cost stays bounded by upstreamSlots and the 30-day cache.
const (
	faviconRateBurst     = pageSize
	faviconRatePerMinute = 300
)

// faviconFetchTimeout bounds a detached flight so a hung provider cannot pin an
// upstream slot for the full client timeout.
const faviconFetchTimeout = 5 * time.Second

var domainRe = regexp.MustCompile(`^[a-z0-9.-]+$`)

// transparentPlaceholder is a 1×1 transparent PNG served on miss or rate-limit
// so the browser never logs a resource error to the console.
var transparentPlaceholder = func() []byte {
	b, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==")
	return b
}()

func faviconHandler(c *cache, l *rateLimiter, metric func()) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		domain := chi.URLParam(req, "domain")
		if len(domain) > 253 || !domainRe.MatchString(domain) {
			writeError(w, http.StatusBadRequest, "invalid_input", "domain is invalid")
			return
		}
		icon := c.getFavicon(req.Context(), domain)
		if icon == nil { // nothing cached yet
			if !l.allow(requestClientKey(req), time.Now()) {
				if metric != nil {
					metric()
				}
				serveRetryablePlaceholder(w)
				return
			}
			// One in-flight fetch per domain: a first-paint crowd hitting the
			// same cold domain would otherwise spend one upstreamSlot each and
			// starve the item and search fetches behind them. The flight runs
			// on a detached context so the leader navigating away does not
			// cancel the fetch every follower is waiting on.
			flightCtx, cancel := context.WithTimeout(context.WithoutCancel(req.Context()), faviconFetchTimeout)
			defer cancel()
			fetched, err, _ := faviconFlights.Do(domain, func() (any, error) {
				if cached := c.getFavicon(flightCtx, domain); cached != nil {
					return cached, nil
				}
				body, err := fetchFavicon(flightCtx, domain)
				// Every upstream error (not_found, unavailable, timeout, redirect)
				// produces a transparent placeholder so the browser never logs a
				// resource error to the console.
				if err != nil || len(body) == 0 {
					c.setFaviconMiss(flightCtx, domain)
					return []byte(nil), nil
				}
				c.setFavicon(flightCtx, domain, body)
				return body, nil
			})
			if err != nil {
				servePlaceholder(w)
				return
			}
			icon, _ = fetched.([]byte)
		}
		if len(icon) == 0 { // fresh or cached miss — serve the placeholder
			servePlaceholder(w)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=2592000, immutable")
		_, _ = w.Write(icon)
	}
}

// serveRetryablePlaceholder answers a rate-limited request. It must not be
// cacheable: the placeholder lives at the real domain's URL, so a 6-hour
// max-age would freeze a blank icon into the browser cache for every domain a
// first-time visitor happened to request past the burst.
func serveRetryablePlaceholder(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(transparentPlaceholder)
}

func servePlaceholder(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=21600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(transparentPlaceholder)
}

func fetchFavicon(ctx context.Context, domain string) ([]byte, error) {
	url := faviconBase + "?domain=" + domain + "&sz=" + faviconSize
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	select {
	case upstreamSlots <- struct{}{}:
		defer func() { <-upstreamSlots }()
	case <-ctx.Done():
		return nil, &upstreamError{Kind: "timeout", Err: ctx.Err()}
	}
	upstreamStats.Lock()
	upstreamStats.requests++
	upstreamStats.Unlock()
	started := time.Now()
	defer func() {
		upstreamStats.Lock()
		upstreamStats.latencyMicros += time.Since(started).Microseconds()
		upstreamStats.Unlock()
	}()
	resp, err := httpClient.Do(req)
	if err != nil {
		upstreamStats.Lock()
		upstreamStats.errors++
		upstreamStats.Unlock()
		kind := "unavailable"
		if ctx.Err() != nil {
			kind = "timeout"
		}
		return nil, &upstreamError{Kind: kind, Err: err}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		kind := "unavailable"
		if resp.StatusCode == http.StatusNotFound {
			kind = "not_found"
		}
		return nil, &upstreamError{Kind: kind, Status: resp.StatusCode, Err: fmt.Errorf("favicon %s: status %d", domain, resp.StatusCode)}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFaviconBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxFaviconBytes {
		return nil, fmt.Errorf("favicon response exceeds %d bytes", maxFaviconBytes)
	}
	return body, nil
}
