package main

// Kofi support-widget proxy. The ko-fi overlay widget is normally loaded from
// storage.ko-fi.com, which adblock filter lists block outright. Serving the
// script and its two stylesheets / logo image through this origin keeps
// script-src 'self' tight AND bypasses domain-based blocking.
//
// The upstream widget references absolute URLs inside the script body, so the
// proxy rewrites them to local /api/support/* paths before caching. The ko-fi
// donation popup iframe itself (ko-fi.com/<handle>) is NOT proxied — payments
// need the real origin; adblockers block the widget script, not the store.

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	kofiUpstreamBase = "https://storage.ko-fi.com/cdn/scripts/"

	kofiCacheKeyScript = "hnterminal:kofi:script"
	kofiCacheKeyPrefix = "hnterminal:kofi:asset:"

	kofiCacheTTL    = 24 * time.Hour
	kofiMaxUpstream = 1 << 20 // 1MB; the widget script is ~22KB
)

// Vars (not consts) so tests can stub the upstream, mirroring algoliaBase.
var kofiScriptUpstream = kofiUpstreamBase + "overlay-widget.js"
var kofiImageUpstream = "https://storage.ko-fi.com/cdn/logomarkLogo.png"

// kofiScriptRewrites maps absolute widget-script URLs to local proxy paths.
// Built at init so tests may retarget the upstream vars before using it.
var kofiScriptRewrites = buildKofiScriptRewrites()

func buildKofiScriptRewrites() []struct{ from, to string } {
	return []struct{ from, to string }{
		{kofiUpstreamBase + "floating-chat-main.css", "/api/support/kofi-asset?name=floating-chat-main.css"},
		{kofiUpstreamBase + "floating-chat-wrapper.css", "/api/support/kofi-asset?name=floating-chat-wrapper.css"},
		{kofiImageUpstream, "/api/support/kofi-asset?name=logomarkLogo.png"},
	}
}

func rewriteKofiScript(body []byte) []byte {
	s := string(body)
	for _, rw := range kofiScriptRewrites {
		s = strings.ReplaceAll(s, rw.from, rw.to)
	}
	return []byte(s)
}

// kofiAssetAllowlist: only these storage.ko-fi.com files may be proxied.
var kofiAssetAllowlist = map[string]string{
	"floating-chat-main.css":    "text/css; charset=utf-8",
	"floating-chat-wrapper.css": "text/css; charset=utf-8",
	"logomarkLogo.png":          "image/png",
}

func fetchUpstreamBytes(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, &upstreamError{Kind: "invalid_input", Err: err}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, &upstreamError{Kind: "unavailable", Err: err}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &upstreamError{Kind: "unavailable", Status: resp.StatusCode, Err: errUpstreamStatus(resp.StatusCode)}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, kofiMaxUpstream+1))
	if err != nil {
		return nil, &upstreamError{Kind: "unavailable", Err: err}
	}
	if len(body) > kofiMaxUpstream {
		return nil, &upstreamError{Kind: "unavailable", Err: errResponseTooLarge(kofiMaxUpstream)}
	}
	return body, nil
}

type httpStatusError struct{ status int }

func (e httpStatusError) Error() string { return http.StatusText(e.status) }
func errUpstreamStatus(status int) error { return httpStatusError{status: status} }
func errResponseTooLarge(n int) error    { return httpStatusError{status: http.StatusRequestEntityTooLarge} }

// kofiScriptHandler serves the overlay widget script, rewritten and cached.
func kofiScriptHandler(c *cache) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if b := c.get(req.Context(), kofiCacheKeyScript); b != nil {
			writeKofiAsset(w, "text/javascript; charset=utf-8", b)
			return
		}
		raw, err := fetchUpstreamBytes(req.Context(), kofiScriptUpstream)
		if err != nil {
			writeUpstreamError(w, err, "support widget is temporarily unavailable")
			return
		}
		rewritten := rewriteKofiScript(raw)
		c.set(req.Context(), kofiCacheKeyScript, rewritten, kofiCacheTTL)
		writeKofiAsset(w, "text/javascript; charset=utf-8", rewritten)
	}
}

// kofiAssetHandler serves allowlisted widget stylesheets and the logo image.
// Unknown names 404 so the proxy can't be turned into an open fetch relay.
func kofiAssetHandler(c *cache) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		name := req.URL.Query().Get("name")
		contentType, ok := kofiAssetAllowlist[name]
		if !ok {
			writeError(w, http.StatusNotFound, "not_found", "unknown support asset")
			return
		}
		cacheKey := kofiCacheKeyPrefix + name
		if b := c.get(req.Context(), cacheKey); b != nil {
			writeKofiAsset(w, contentType, b)
			return
		}
		upstream := kofiUpstreamBase + name
		if strings.HasSuffix(name, ".png") {
			upstream = kofiImageUpstream
		}
		body, err := fetchUpstreamBytes(req.Context(), upstream)
		if err != nil {
			writeUpstreamError(w, err, "support asset is temporarily unavailable")
			return
		}
		c.set(req.Context(), cacheKey, body, kofiCacheTTL)
		writeKofiAsset(w, contentType, body)
	}
}

func writeKofiAsset(w http.ResponseWriter, contentType string, body []byte) {
	w.Header().Set("Content-Type", contentType)
	// Long cache: these assets change rarely, the Redis TTL bounds staleness.
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(body)
}
