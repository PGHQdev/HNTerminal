package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// frontPageDepth is how many items deep the assembled section goes. Enough to
// fill terminal-mode density; exact depth is tuned against poll volume in ticket 04.
const frontPageDepth = 100

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/api/section/top", func(w http.ResponseWriter, req *http.Request) {
		stories, err := assembleSection(req.Context(), "topstories", frontPageDepth)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(stories)
	})

	addr := ":" + envOr("PORT", "8080")
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
