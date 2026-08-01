package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/go-chi/chi/v5"
)

// faviconBase is the upstream favicon provider — Google's s2 service, which
// returns a small pre-sized PNG per domain (or 404 for none), an order of
// magnitude smaller than a raw .ico. We always fetch from this fixed host with
// the domain as a query value, never from the domain itself — so a
// caller-supplied domain can't point our fetch anywhere (no SSRF). Overridden in tests.
var faviconBase = "https://www.google.com/s2/favicons"

// faviconSize is the requested icon edge in px. Rendered ~13px in the grid; 32
// stays crisp on retina while keeping each icon well under a KB.
const faviconSize = "32"

// maxFaviconBytes caps a single icon; favicons are tiny, this just bounds a
// hostile or broken upstream response.
const maxFaviconBytes = 64 << 10

// domainRe is the whitelist for the {domain} path param: hostname characters
// only. It doubles as path-traversal defense before the value reaches faviconBase.
var domainRe = regexp.MustCompile(`^[a-z0-9.-]+$`)

func faviconHandler(c *cache) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		domain := chi.URLParam(req, "domain")
		if len(domain) > 253 || !domainRe.MatchString(domain) {
			writeError(w, http.StatusBadRequest, "invalid_input", "domain is invalid")
			return
		}
		icon := c.getFavicon(req.Context(), domain)
		if icon == nil { // nothing cached yet
			body, err := fetchFavicon(req.Context(), domain)
			if err != nil {
				var upstream *upstreamError
				if errors.As(err, &upstream) && upstream.Kind == "not_found" {
					c.setFaviconMiss(req.Context(), domain) // brief negative cache
					noFavicon(w)
					return
				}
				writeUpstreamError(w, err, "favicon is temporarily unavailable")
				return
			}
			if len(body) == 0 {
				c.setFaviconMiss(req.Context(), domain) // brief negative cache
				noFavicon(w)
				return
			}
			c.setFavicon(req.Context(), domain, body)
			icon = body
		} else if len(icon) == 0 { // cached miss — don't re-fetch
			noFavicon(w)
			return
		}
		// The provider returns PNG; serve it as such. Let the browser cache it too.
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(icon)
	}
}

// noFavicon is the "no icon for this domain" response. The Cache-Control lets
// the browser stop re-requesting it too, so an iconless domain costs one 404.
func noFavicon(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "public, max-age=3600")
	writeError(w, http.StatusNotFound, "not_found", "favicon was not found")
}

func fetchFavicon(ctx context.Context, domain string) ([]byte, error) {
	// domain is whitelisted to hostname chars, all URL-query-safe, so it needs
	// no escaping; httpClient follows the provider's redirect to the image.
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
