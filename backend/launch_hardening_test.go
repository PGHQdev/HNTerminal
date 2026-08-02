package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func TestGetJSONBoundsResponseBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, strings.Repeat("x", maxItemJSONBytes+1))
	}))
	defer srv.Close()

	var got map[string]any
	err := getJSON(context.Background(), srv.URL, &got, maxItemJSONBytes)
	if err == nil || !strings.Contains(err.Error(), "response body exceeds") {
		t.Fatalf("getJSON error = %v, want bounded-body error", err)
	}
}

func TestSanitizeCommentHTML(t *testing.T) {
	got := sanitizeCommentHTML(`<p onclick="evil()">safe <script>alert(1)</script><a href="javascript:alert(1)">bad</a><a href="https://example.com">ok</a><img src="x"></p>`)
	if strings.Contains(got, "script") || strings.Contains(got, "onclick") || strings.Contains(got, "javascript:") || strings.Contains(got, "img") {
		t.Fatalf("unsafe HTML survived: %s", got)
	}
	if !strings.Contains(got, `href="https://example.com"`) || !strings.Contains(got, "safe") {
		t.Fatalf("safe content missing: %s", got)
	}
}

func TestItemHandlerReturnsSanitizedDetailAndStableNotFound(t *testing.T) {
	algoliaBefore := algoliaBase
	t.Cleanup(func() { algoliaBase = algoliaBefore })
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/items/42" {
			fmt.Fprint(w, `{"id":42,"title":"story","points":2,"author":"","children":[{"id":7,"author":"alice","text":"<p onclick=\"evil()\">safe<script>x</script><a href=\"javascript:bad\">bad</a></p>"}]}`)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	algoliaBase = srv.URL

	r := chi.NewRouter()
	r.Get("/api/item/{id}", itemHandler((*cache)(nil), nil, nil))
	response := httptest.NewRecorder()
	r.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/item/42", nil))
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "script") || strings.Contains(response.Body.String(), "onclick") || strings.Contains(response.Body.String(), "javascript:") {
		t.Fatalf("item response status=%d body=%s", response.Code, response.Body.String())
	}

	notFound := httptest.NewRecorder()
	r.ServeHTTP(notFound, httptest.NewRequest(http.MethodGet, "/api/item/404", nil))
	if notFound.Code != http.StatusNotFound || !strings.Contains(notFound.Body.String(), `"error":"not_found"`) {
		t.Fatalf("not found status=%d body=%s", notFound.Code, notFound.Body.String())
	}
}

func TestRateLimiterHonorsBurstPerClient(t *testing.T) {
	limiter := newRateLimiter(30, 2)
	now := time.Unix(100, 0)
	if !limiter.allow("client", now) || !limiter.allow("client", now) || limiter.allow("client", now) {
		t.Fatal("rate limiter did not enforce burst")
	}
}

func TestSectionHandlerServesPreviousPayloadWhenRefreshFails(t *testing.T) {
	var fail atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		if r.URL.Path == "/topstories.json" {
			fmt.Fprint(w, "[1]")
			return
		}
		fmt.Fprint(w, `{"id":1,"title":"cached","score":1,"type":"story"}`)
	}))
	defer srv.Close()
	baseBefore := baseURL
	baseURL = srv.URL
	t.Cleanup(func() { baseURL = baseBefore })

	r := chi.NewRouter()
	r.Get("/api/section/{section}", sectionHandler(testDB(t), nil, newSectionMemory()))
	first := httptest.NewRecorder()
	r.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/section/top", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("initial status=%d", first.Code)
	}
	fail.Store(true)
	second := httptest.NewRecorder()
	r.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/api/section/top", nil))
	if second.Code != http.StatusOK || second.Header().Get("X-HNTerminal-Stale") != "true" {
		t.Fatalf("stale status=%d header=%q body=%s", second.Code, second.Header().Get("X-HNTerminal-Stale"), second.Body.String())
	}
}

func TestToCommentsTruncatesNodeAndDepthLimits(t *testing.T) {
	root := &algoliaItem{ID: 1, Author: "a", Text: "root"}
	current := root
	for i := 2; i <= maxCommentDepth+5; i++ {
		child := &algoliaItem{ID: i, Author: "a", Text: fmt.Sprintf("comment %d", i)}
		current.Children = []*algoliaItem{child}
		current = child
	}

	comments, truncated := toCommentsBounded([]*algoliaItem{root})
	count, depth := treeStats(comments)
	if !truncated || count > maxCommentNodes || depth > maxCommentDepth {
		t.Fatalf("bounded tree truncated=%v count=%d depth=%d", truncated, count, depth)
	}
}

func TestReadyHandlerTransitionsAfterSuccessfulTick(t *testing.T) {
	status := &pollStatus{}
	h := readyHandler(status)

	before := httptest.NewRecorder()
	h(before, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if before.Code != http.StatusServiceUnavailable {
		t.Fatalf("before tick status %d, want 503", before.Code)
	}

	status.markSuccess(time.Now())
	after := httptest.NewRecorder()
	h(after, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if after.Code != http.StatusOK {
		t.Fatalf("after tick status %d, want 200", after.Code)
	}
}

func TestPollAllSectionsDeduplicatesItemFetches(t *testing.T) {
	sectionsBefore := sections
	t.Cleanup(func() { sections = sectionsBefore })
	sections = []Section{{"top", "topstories"}, {"new", "newstories"}, {"best", "beststories"}, {"ask", "askstories"}, {"show", "showstories"}, {"jobs", "jobstories"}}

	var itemFetches int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "stories.json") {
			fmt.Fprint(w, "[1,2]")
			return
		}
		var id int
		fmt.Sscanf(r.URL.Path, "/item/%d.json", &id)
		atomic.AddInt32(&itemFetches, 1)
		fmt.Fprintf(w, `{"id":%d,"title":"story %d","score":10,"type":"story"}`, id, id)
	}))
	defer srv.Close()
	baseBefore := baseURL
	baseURL = srv.URL
	t.Cleanup(func() { baseURL = baseBefore })

	got, err := pollAllSections(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&itemFetches) != 2 {
		t.Fatalf("item fetches = %d, want 2", itemFetches)
	}
	if len(got["top"]) != 2 || len(got["jobs"]) != 2 {
		t.Fatalf("section payloads missing stories: top=%d jobs=%d", len(got["top"]), len(got["jobs"]))
	}
}

func TestRecordPollTickIsAtomicOnFailure(t *testing.T) {
	db := testDB(t)
	initial := make(map[string][]Story)
	for _, sec := range sections {
		initial[sec.Key] = []Story{{ID: 1, Title: "old"}}
	}
	if err := recordPollTick(db, initial, 100); err != nil {
		t.Fatal(err)
	}
	if err := recordPollTick(db, map[string][]Story{"top": {{ID: 2, Title: "new"}}}, 200); err == nil {
		t.Fatal("recordPollTick unexpectedly accepted invalid section map")
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM stories`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("stories after failed tick = %d, want 1", count)
	}
}

func TestMigrationRecordsSchemaVersion(t *testing.T) {
	db := testDB(t)
	var version int
	if err := db.QueryRow(`SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version < 1 {
		t.Fatalf("schema version = %d, want >= 1", version)
	}
}

var _ *sql.DB
var _ = json.Valid
