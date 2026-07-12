package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// frontPageDepth is how many items deep the assembled section goes. Enough to
// fill terminal-mode density; exact depth is tuned against poll volume in ticket 04.
const frontPageDepth = 100

func main() {
	db, err := openDB(envOr("DB_PATH", "hnmax.db"))
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	c := newCache(os.Getenv("REDIS_ADDR"))

	topSec, _ := sectionByKey("top")
	p := &poller{db: db, cache: c, interval: pollInterval(), sec: topSec, depth: frontPageDepth}
	go p.run(context.Background())

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/api/section/{section}", sectionHandler(db, c))
	r.Get("/api/item/{id}", itemHandler)
	r.Get("/api/favicon/{domain}", faviconHandler(c))

	addr := ":" + envOr("PORT", "8080")
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}

func sectionHandler(db *sql.DB, c *cache) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		sec, ok := sectionByKey(chi.URLParam(req, "section"))
		if !ok {
			http.Error(w, "unknown section", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if b := c.getSection(req.Context(), sec.Key); b != nil {
			_, _ = w.Write(b) // cache hit: serve the assembled payload verbatim
			return
		}
		payload, err := buildSection(req.Context(), db, sec, time.Now().Unix())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		c.setSection(req.Context(), sec.Key, payload) // read-through fill
		_, _ = w.Write(payload)
	}
}

// buildSection assembles a section from source and attaches its read-time
// signals, returning the JSON payload the API serves and the cache stores.
func buildSection(ctx context.Context, db *sql.DB, sec Section, now int64) ([]byte, error) {
	stories, err := assembleSection(ctx, sec.List, frontPageDepth)
	if err != nil {
		return nil, err
	}
	enrichStories(db, stories, now)
	return json.Marshal(stories)
}

// enrichStories attaches the read-time derived signals (velocity, heat,
// controversy) to already-assembled stories, in place.
func enrichStories(db *sql.DB, stories []Story, now int64) {
	for i := range stories {
		stories[i].Controversy = controversy(stories[i].Score, stories[i].Descendants)
		vel, heat, err := storyVelocity(db, int64(stories[i].ID), stories[i].Time, now)
		if err != nil {
			log.Printf("velocity %d: %v", stories[i].ID, err)
			continue
		}
		stories[i].Velocity = vel
		stories[i].Heat = heat
	}
}

func pollInterval() time.Duration {
	if v := os.Getenv("POLL_INTERVAL_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 3 * time.Minute
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
