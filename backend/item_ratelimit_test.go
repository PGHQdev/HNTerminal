package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

// fakeItemCache is an in-memory itemCache for exercising the miss-only
// rate-limit path without Redis. ADR-0004: cache is never the source of truth,
// so a nil/miss is indistinguishable from "reassemble from upstream".
type fakeItemCache struct {
	items map[int][]byte
	sets  int
}

func (f *fakeItemCache) getItem(_ context.Context, id int) []byte { return f.items[id] }
func (f *fakeItemCache) setItem(_ context.Context, id int, p []byte) {
	if f.items == nil {
		f.items = make(map[int][]byte)
	}
	f.items[id] = p
	f.sets++
}

// algoliaItemServer returns a handler serving minimal valid item JSON for any
// /items/{id} path, so assembleItem can run without hitting the real network.
func algoliaItemServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var id int
		_, _ = fmt.Sscanf(r.URL.Path, "/items/%d", &id)
		fmt.Fprintf(w, `{"id":%d,"title":"story %d","points":1,"author":"","children":[]}`, id, id)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestItemHandlerCacheHitConsumesNoToken proves the headline behavior of
// ADR-0007: two cached reads of the same item serve from Redis and leave the
// rate-limit token bucket untouched.
func TestItemHandlerCacheHitConsumesNoToken(t *testing.T) {
	payload, err := json.Marshal(ItemDetail{ID: 42, Title: "cached", Points: 7})
	if err != nil {
		t.Fatal(err)
	}
	c := &fakeItemCache{items: map[int][]byte{42: payload}}
	limiter := newRateLimiter(30, 6)
	var rejects int32
	r := chi.NewRouter()
	r.Get("/api/item/{id}", itemHandler(c, limiter, func() { atomic.AddInt32(&rejects, 1) }))

	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/item/42", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("cached read %d: status=%d body=%s", i, rec.Code, rec.Body.String())
		}
		var got ItemDetail
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got.ID != 42 || got.Title != "cached" {
			t.Fatalf("cached read %d body=%s err=%v", i, rec.Body.String(), err)
		}
	}
	if rejects != 0 {
		t.Fatalf("rate limiter rejected %d cached reads, want 0", rejects)
	}
	// No token spent: the bucket still holds the full burst of 6. Probe it on a
	// fresh key at a fixed instant so refill cannot mask a leaked token.
	now := time.Unix(1000, 0)
	for i := 0; i < 6; i++ {
		if !limiter.allow("probe", now) {
			t.Fatalf("allow %d after cached reads returned false; tokens were consumed by a cache hit", i)
		}
	}
	if limiter.allow("probe", now) {
		t.Fatal("7th allow succeeded; cached reads must not have spent any tokens")
	}
}

// TestItemHandlerUncachedBurstStillRateLimits proves misses still 429: a burst
// of distinct uncached ids exhausts the 30/min-burst-6 item bucket, so the 7th
// distinct miss is rejected even though earlier ones fetched and cached fine.
func TestItemHandlerUncachedBurstStillRateLimits(t *testing.T) {
	prev := algoliaBase
	algoliaBase = algoliaItemServer(t).URL
	t.Cleanup(func() { algoliaBase = prev })

	c := &fakeItemCache{items: map[int][]byte{}}
	limiter := newRateLimiter(30, 6)
	var rejects int32
	r := chi.NewRouter()
	r.Get("/api/item/{id}", itemHandler(c, limiter, func() { atomic.AddInt32(&rejects, 1) }))

	ok := 0
	for i := 1; i <= 7; i++ {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/item/%d", i), nil))
		switch rec.Code {
		case http.StatusOK:
			ok++
		case http.StatusTooManyRequests:
		default:
			t.Fatalf("item %d: unexpected status %d body=%s", i, rec.Code, rec.Body.String())
		}
	}
	if ok != 6 {
		t.Fatalf("successful uncached reads = %d, want 6 (burst), rejects=%d", ok, rejects)
	}
	if rejects != 1 {
		t.Fatalf("rate-limit rejects = %d, want 1", rejects)
	}
}

// TestSearchLimiterUnchangedAt30Burst6 proves splitting /api/search onto its own
// limiter left its behavior intact: 30/min, burst 6, so 6 requests pass and the
// 7th is rejected — independent of the item bucket.
func TestSearchLimiterUnchangedAt30Burst6(t *testing.T) {
	prev := algoliaBase
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"hits":[{"objectID":"1","title":"hit","points":1}],"page":0,"nbPages":1}`))
	}))
	t.Cleanup(srv.Close)
	algoliaBase = srv.URL
	t.Cleanup(func() { algoliaBase = prev })

	searchLimit := newRateLimiter(30, 6)
	var rejects int32
	h := rateLimitMiddleware(searchLimit, func() { atomic.AddInt32(&rejects, 1) })(searchHandler(nil))

	ok := 0
	for i := 0; i < 7; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/search?q=hello", nil))
		switch rec.Code {
		case http.StatusOK:
			ok++
		case http.StatusTooManyRequests:
		default:
			t.Fatalf("search request %d: unexpected status %d body=%s", i, rec.Code, rec.Body.String())
		}
	}
	if ok != 6 {
		t.Fatalf("successful search requests = %d, want 6, rejects=%d", ok, rejects)
	}
	if rejects != 1 {
		t.Fatalf("search rate-limit rejects = %d, want 1", rejects)
	}
}
