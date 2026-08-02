package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

// A nil cache (Redis disabled/unreachable) must behave as a pure miss: no
// panic, get returns nil, set is a no-op. This is what makes cache loss
// harmless (ADR-0004).
func TestNilCacheDegradesToMiss(t *testing.T) {
	var c *cache // nil
	if got := c.getSection(context.Background(), "top"); got != nil {
		t.Errorf("nil cache getSection = %q, want nil (miss)", got)
	}
	c.setSection(context.Background(), "top", []byte(`[]`)) // must not panic
}

// Criterion 4: a cold cache still serves correct data, reassembled from source.
// With cache nil, the handler assembles live from the fake HN and enriches —
// controversy must be present, proving the read-through build path.
func TestSectionHandlerColdCacheReassembles(t *testing.T) {
	ids := []int{1, 2, 3}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/topstories.json" {
			fmt.Fprint(w, jsonInts(ids))
			return
		}
		var id int
		fmt.Sscanf(r.URL.Path, "/item/%d.json", &id)
		// score=id*10, descendants=id*5 -> controversy 0.5 for every id.
		fmt.Fprintf(w, `{"id":%d,"title":"s%d","score":%d,"descendants":%d,"by":"u","type":"story"}`,
			id, id, id*10, id*5)
	}))
	defer srv.Close()
	baseURL = srv.URL

	db := testDB(t)
	r := chi.NewRouter()
	r.Get("/api/section/{section}", sectionHandler(db, nil)) // nil = cold/disabled cache

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/section/top", nil)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200 (body %q)", rec.Code, rec.Body.String())
	}
	var got SectionPage
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Page != 0 || got.PageSize != pageSize || got.Total != len(ids) || got.TotalPages != 1 || got.HasMore {
		t.Fatalf("envelope meta = %+v", got)
	}
	if len(got.Stories) != len(ids) {
		t.Fatalf("got %d stories, want %d", len(got.Stories), len(ids))
	}
	// descendants/score = (id*5)/(id*10) = 0.5 for every story: enrichment ran.
	for _, s := range got.Stories {
		if s.Controversy != 0.5 {
			t.Errorf("id %d: controversy %v, want 0.5 (enrichment missing on cold path)", s.ID, s.Controversy)
		}
	}
}
