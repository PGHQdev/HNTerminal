package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// fakeHN serves a topstories list and per-item payloads, and tracks the peak
// number of concurrent item fetches so we can assert the fan-out stays bounded.
func fakeHN(t *testing.T, ids []int) (*httptest.Server, *int32) {
	t.Helper()
	var inflight, peak int32
	mux := http.NewServeMux()
	mux.HandleFunc("/topstories.json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, jsonInts(ids))
	})
	mux.HandleFunc("/item/", func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&inflight, 1)
		for {
			p := atomic.LoadInt32(&peak)
			if n <= p || atomic.CompareAndSwapInt32(&peak, p, n) {
				break
			}
		}
		defer atomic.AddInt32(&inflight, -1)
		var id int
		fmt.Sscanf(r.URL.Path, "/item/%d.json", &id)
		fmt.Fprintf(w, `{"id":%d,"title":"story %d","score":%d,"by":"u%d","type":"story"}`, id, id, id*10, id)
	})
	return httptest.NewServer(mux), &peak
}

func jsonInts(ids []int) string {
	out := "["
	for i, id := range ids {
		if i > 0 {
			out += ","
		}
		out += fmt.Sprint(id)
	}
	return out + "]"
}

func TestControversy(t *testing.T) {
	cases := []struct {
		name            string
		score, comments int
		want            float64
	}{
		{"calm: comments below points", 200, 40, 0.2},
		{"flame war: comments exceed points", 30, 90, 3.0},
		{"even: ratio exactly one", 50, 50, 1.0},
		{"zero score clamps to one", 0, 5, 5.0},
	}
	for _, c := range cases {
		if got := controversy(c.score, c.comments); got != c.want {
			t.Errorf("%s: controversy(%d,%d)=%v, want %v", c.name, c.score, c.comments, got, c.want)
		}
	}
}

func TestAssembleSectionPreservesOrder(t *testing.T) {
	ids := []int{5, 3, 9, 1, 7}
	srv, _ := fakeHN(t, ids)
	defer srv.Close()
	baseURL = srv.URL

	got, err := assembleSection(context.Background(), "topstories", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(ids) {
		t.Fatalf("got %d stories, want %d", len(got), len(ids))
	}
	for i, id := range ids {
		if got[i].ID != id {
			t.Errorf("position %d: got id %d, want %d (order not preserved)", i, got[i].ID, id)
		}
		if got[i].Score != id*10 {
			t.Errorf("id %d: got score %d, want %d", id, got[i].Score, id*10)
		}
	}
}

func TestAssembleSectionSkipsFailedAndDeleted(t *testing.T) {
	ids := []int{1, 2, 3, 4}
	mux := http.NewServeMux()
	mux.HandleFunc("/topstories.json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, jsonInts(ids))
	})
	mux.HandleFunc("/item/", func(w http.ResponseWriter, r *http.Request) {
		var id int
		fmt.Sscanf(r.URL.Path, "/item/%d.json", &id)
		switch id {
		case 2:
			w.WriteHeader(http.StatusInternalServerError) // transient blip
		case 3:
			fmt.Fprint(w, "null") // deleted item
		default:
			fmt.Fprintf(w, `{"id":%d,"title":"s%d","score":1,"by":"u","type":"story"}`, id, id)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	baseURL = srv.URL

	got, err := assembleSection(context.Background(), "topstories", 100)
	if err != nil {
		t.Fatal(err)
	}
	wantIDs := []int{1, 4}
	if len(got) != len(wantIDs) {
		t.Fatalf("got %d stories, want %d (%+v)", len(got), len(wantIDs), got)
	}
	for i, id := range wantIDs {
		if got[i].ID != id {
			t.Errorf("position %d: got id %d, want %d (order not preserved among survivors)", i, got[i].ID, id)
		}
	}
}

func TestAssembleSectionRespectsLimit(t *testing.T) {
	ids := make([]int, 50)
	for i := range ids {
		ids[i] = i + 1
	}
	srv, _ := fakeHN(t, ids)
	defer srv.Close()
	baseURL = srv.URL

	got, err := assembleSection(context.Background(), "topstories", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 10 {
		t.Fatalf("got %d stories, want 10", len(got))
	}
}

func TestAssembleSectionBoundsConcurrency(t *testing.T) {
	ids := make([]int, 100)
	for i := range ids {
		ids[i] = i + 1
	}
	srv, peak := fakeHN(t, ids)
	defer srv.Close()
	baseURL = srv.URL

	if _, err := assembleSection(context.Background(), "topstories", 100); err != nil {
		t.Fatal(err)
	}
	if p := atomic.LoadInt32(peak); p > maxConcurrency {
		t.Errorf("peak concurrency %d exceeded bound %d", p, maxConcurrency)
	}
}
