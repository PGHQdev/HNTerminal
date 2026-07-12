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

	p := &poller{db: db, interval: pollInterval(), list: "topstories", depth: frontPageDepth}
	go p.run(context.Background())

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/api/section/{section}", sectionHandler(db))
	r.Get("/api/item/{id}", itemHandler)

	addr := ":" + envOr("PORT", "8080")
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}

func sectionHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		sec, ok := sectionByKey(chi.URLParam(req, "section"))
		if !ok {
			http.Error(w, "unknown section", http.StatusNotFound)
			return
		}
		stories, err := assembleSection(req.Context(), sec.List, frontPageDepth)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		now := time.Now().Unix()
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
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(stories)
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
