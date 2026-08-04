package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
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

func TestFaviconRateLimitedPlaceholderIsNotCacheable(t *testing.T) {
	r := faviconRouter(nil, newRateLimiter(1, 1))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/favicon/first.test", nil))

	// Second request has no tokens left. The placeholder it serves sits at the
	// real domain's URL, so caching it would blank that icon for hours.
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/favicon/second.test", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("rate-limited: status %d, want 200 placeholder", rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("rate-limited Cache-Control %q, want no-store", cc)
	}
}

func TestFaviconCoalescesConcurrentFetchesPerDomain(t *testing.T) {
	var hits int32
	release := make(chan struct{})
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		<-release
		fmt.Fprint(w, "ICONBYTES")
	}))
	defer provider.Close()
	faviconBase = provider.URL

	r := faviconRouter(nil, newRateLimiter(9999, 9999))
	const callers = 8
	done := make(chan *httptest.ResponseRecorder, callers)
	for i := 0; i < callers; i++ {
		go func() {
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/favicon/shared.test", nil))
			done <- rec
		}()
	}
	// Let every caller reach the singleflight before the provider answers.
	for atomic.LoadInt32(&hits) == 0 {
		runtime.Gosched()
	}
	close(release)
	for i := 0; i < callers; i++ {
		rec := <-done
		if rec.Body.String() != "ICONBYTES" {
			t.Errorf("caller %d body %q, want ICONBYTES", i, rec.Body.String())
		}
	}
	if n := atomic.LoadInt32(&hits); n != 1 {
		t.Errorf("upstream fetches %d, want 1", n)
	}
}
