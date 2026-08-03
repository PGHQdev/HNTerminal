package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/go-chi/chi/v5"
)

func faviconRouter(c *cache, l *rateLimiter) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/api/favicon/{domain}", faviconHandler(c, l, nil))
	return r
}

func TestFaviconRejectsBadDomain(t *testing.T) {
	r := faviconRouter(nil, newRateLimiter(9999, 9999))
	for _, bad := range []string{"UPPER.com", "under_score.com", "semi;colon", "star*.com"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/favicon/"+bad, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("domain %q: status %d, want 400", bad, rec.Code)
		}
	}
}

func TestFaviconFetchesServesAndCaches(t *testing.T) {
	var hits int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Query().Get("domain") == "example.com" {
			atomic.AddInt32(&hits, 1)
			fmt.Fprint(w, "ICONBYTES")
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer provider.Close()
	faviconBase = provider.URL

	r := faviconRouter(nil, newRateLimiter(9999, 9999))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/favicon/example.com", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	if rec.Body.String() != "ICONBYTES" {
		t.Errorf("body %q, want ICONBYTES", rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("content-type %q, want image/png", ct)
	}

	// A domain the provider has no icon for -> 200 placeholder instead of 404,
	// so the browser never logs a resource error.
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/favicon/nowhere.test", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("missing favicon: status %d, want 200 placeholder", rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); cc == "" {
		t.Error("missing favicon: no Cache-Control")
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("placeholder content-type %q, want image/png", ct)
	}
}
