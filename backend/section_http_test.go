package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-chi/chi/v5"
)

// The ?page= contract is what the client's append/prefetch loop relies on, so
// exercise it over real HTTP rather than only through paginateStories.
func TestSectionHandlerPageQuery(t *testing.T) {
	ids := make([]int, 150)
	for i := range ids {
		ids[i] = i + 1
	}
	srv, _ := fakeHN(t, ids)
	defer srv.Close()
	baseURL = srv.URL

	r := chi.NewRouter()
	r.Get("/api/section/{section}", sectionHandler(testDB(t), nil))

	cases := []struct {
		name       string
		query      string
		wantStatus int
		wantLen    int
		wantFirst  int
		wantPage   int
		wantMore   bool
	}{
		{name: "no page defaults to the first slice", query: "", wantStatus: http.StatusOK, wantLen: pageSize, wantFirst: 1, wantPage: 0, wantMore: true},
		{name: "page 0 is the first slice", query: "?page=0", wantStatus: http.StatusOK, wantLen: pageSize, wantFirst: 1, wantPage: 0, wantMore: true},
		{name: "page 1 is the remainder", query: "?page=1", wantStatus: http.StatusOK, wantLen: 50, wantFirst: 101, wantPage: 1, wantMore: false},
		{name: "negative page rejected", query: "?page=-1", wantStatus: http.StatusBadRequest},
		{name: "non-numeric page rejected", query: "?page=abc", wantStatus: http.StatusBadRequest},
		{name: "fractional page rejected", query: "?page=1.5", wantStatus: http.StatusBadRequest},
		{name: "page at the cap rejected", query: "?page=5", wantStatus: http.StatusBadRequest},
		{name: "page past the cap rejected", query: "?page=99", wantStatus: http.StatusBadRequest},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/section/top"+c.query, nil))
			if rec.Code != c.wantStatus {
				t.Fatalf("status %d, want %d (body %q)", rec.Code, c.wantStatus, rec.Body.String())
			}
			if c.wantStatus != http.StatusOK {
				var body errorResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode error body: %v", err)
				}
				if body.Error != "invalid_input" {
					t.Fatalf("error code %q, want invalid_input", body.Error)
				}
				return
			}
			var got SectionPage
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got.Page != c.wantPage || got.PageSize != pageSize || got.Total != len(ids) || got.TotalPages != 2 || got.HasMore != c.wantMore {
				t.Fatalf("envelope meta = %+v", got)
			}
			if len(got.Stories) != c.wantLen {
				t.Fatalf("got %d stories, want %d", len(got.Stories), c.wantLen)
			}
			if got.Stories[0].ID != c.wantFirst {
				t.Fatalf("first story id %d, want %d", got.Stories[0].ID, c.wantFirst)
			}
		})
	}
}

func TestSectionPageParam(t *testing.T) {
	cases := []struct {
		raw      string
		wantPage int
		wantOK   bool
	}{
		{raw: "", wantPage: 0, wantOK: true},
		{raw: "0", wantPage: 0, wantOK: true},
		{raw: "4", wantPage: 4, wantOK: true},
		{raw: "5", wantOK: false},
		{raw: "-1", wantOK: false},
		{raw: "abc", wantOK: false},
		{raw: " 1", wantOK: false},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "/api/section/top?page="+url.QueryEscape(c.raw), nil)
		page, ok := sectionPageParam(req)
		if ok != c.wantOK || page != c.wantPage {
			t.Errorf("page=%q -> (%d, %v), want (%d, %v)", c.raw, page, ok, c.wantPage, c.wantOK)
		}
	}
}

// A reader opening a section and then flipping through a few with [ / ] must
// never see page 0 rate-limited — that would look like a broken app.
func TestSectionRateLimitAbsorbsSectionSwitches(t *testing.T) {
	limiter := newRateLimiter(sectionRatePerMinute, sectionRateBurst)
	handler := rateLimitMiddleware(limiter, nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	const opens = 4 // initial view plus three section switches
	for open := 0; open < opens; open++ {
		for request := 0; request < sectionRequestsPerOpen; request++ {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/section/top", nil)
			req.RemoteAddr = "198.51.100.7:54321"
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("open %d request %d: status %d, want 200 after %d requests",
					open, request, rec.Code, open*sectionRequestsPerOpen+request+1)
			}
		}
	}
}
