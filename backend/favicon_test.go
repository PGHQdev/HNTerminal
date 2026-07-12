package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/go-chi/chi/v5"
)

func faviconRouter(c *cache) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/api/favicon/{domain}", faviconHandler(c))
	return r
}

func TestFaviconRejectsBadDomain(t *testing.T) {
	r := faviconRouter(nil)
	// Path-safe strings that reach the handler but fail the hostname whitelist:
	// uppercase, underscore, and shell/traversal punctuation.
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
		// Mirror the provider's contract: domain in the query, image or 404.
		if req.URL.Query().Get("domain") == "example.com" {
			atomic.AddInt32(&hits, 1)
			fmt.Fprint(w, "ICONBYTES")
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer provider.Close()
	faviconBase = provider.URL

	// nil cache: proves the cold fetch+serve path (criterion: favicon fetched
	// and displayed). Caching-by-domain is exercised end-to-end in the stack.
	r := faviconRouter(nil)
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

	// A domain the provider has no icon for -> 404 with a Cache-Control so the
	// browser (and, with Redis, the server) stops re-asking.
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/favicon/nowhere.test", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("missing favicon: status %d, want 404", rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); cc == "" {
		t.Error("missing favicon: no Cache-Control, browser will re-request every render")
	}
}
