package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/go-chi/chi/v5"
)

var faviconBase = "https://www.google.com/s2/favicons"

const faviconSize = "32"

const maxFaviconBytes = 64 << 10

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
				metric()
				servePlaceholder(w)
				return
			}
			body, err := fetchFavicon(req.Context(), domain)
			if err != nil {
				var upstream *upstreamError
				if errors.As(err, &upstream) && upstream.Kind == "not_found" {
					c.setFaviconMiss(req.Context(), domain)
					servePlaceholder(w)
					return
				}
				writeUpstreamError(w, err, "favicon is temporarily unavailable")
				return
			}
			if len(body) == 0 {
				c.setFaviconMiss(req.Context(), domain)
				servePlaceholder(w)
				return
			}
			c.setFavicon(req.Context(), domain, body)
			icon = body
		} else if len(icon) == 0 { // cached miss — serve the placeholder
			servePlaceholder(w)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=2592000, immutable")
		_, _ = w.Write(icon)
	}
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
