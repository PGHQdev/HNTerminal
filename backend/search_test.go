package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestSearchShortQueryNoUpstream(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	prev := algoliaBase
	algoliaBase = srv.URL
	t.Cleanup(func() { algoliaBase = prev })

	for _, q := range []string{"", " ", "a", " a "} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/search?q="+strings.ReplaceAll(q, " ", "%20"), nil)
		searchHandler(nil)(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("q=%q status = %d, want 200", q, rec.Code)
		}
		var body SearchResponse
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("q=%q decode: %v", q, err)
		}
		if len(body.Hits) != 0 || body.Page != 0 || body.NbPages != 0 {
			t.Fatalf("q=%q body = %+v, want empty hits", q, body)
		}
	}
	if hits.Load() != 0 {
		t.Fatalf("upstream called %d times, want 0", hits.Load())
	}
}

func TestSearchMapsAlgoliaHits(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.RawQuery, "tags=story") {
			t.Errorf("query missing tags=story: %s", r.URL.RawQuery)
		}
		if !strings.Contains(r.URL.RawQuery, "hitsPerPage=30") {
			t.Errorf("query missing hitsPerPage=30: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"hits":[
				{"objectID":"42","title":"Hello Search","url":"https://example.com","points":10,"num_comments":3,"created_at_i":1800000000,"author":"pg"},
				{"objectID":"bad","title":"skip","points":1},
				{"objectID":"43","title":"","points":1,"author":"x"}
			],
			"page":0,
			"nbPages":2
		}`))
	}))
	t.Cleanup(srv.Close)
	prev := algoliaBase
	algoliaBase = srv.URL
	t.Cleanup(func() { algoliaBase = prev })

	rec := httptest.NewRecorder()
	searchHandler(nil)(rec, httptest.NewRequest(http.MethodGet, "/api/search?q=hello", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 body=%s", rec.Code, rec.Body.String())
	}
	var body SearchResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Page != 0 || body.NbPages != 2 {
		t.Fatalf("page meta = %d/%d, want 0/2", body.Page, body.NbPages)
	}
	if len(body.Hits) != 1 {
		t.Fatalf("hits = %d, want 1 (skip bad id and empty title)", len(body.Hits))
	}
	hit := body.Hits[0]
	if hit.ID != 42 || hit.Title != "Hello Search" || hit.URL != "https://example.com" ||
		hit.Points != 10 || hit.NumComments != 3 || hit.CreatedAtI != 1800000000 || hit.Author != "pg" {
		t.Fatalf("hit = %+v", hit)
	}
}

func TestSearchUpstreamError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	prev := algoliaBase
	algoliaBase = srv.URL
	t.Cleanup(func() { algoliaBase = prev })

	rec := httptest.NewRecorder()
	searchHandler(nil)(rec, httptest.NewRequest(http.MethodGet, "/api/search?q=hello", nil))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rec.Code)
	}
}
