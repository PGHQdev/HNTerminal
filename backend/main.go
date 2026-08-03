package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(runHealthcheck())
	}
	if len(os.Args) > 1 && (os.Args[1] == "backup" || os.Args[1] == "verify-db") {
		os.Exit(runDatabaseCommand(os.Args[1], os.Args[2:]))
	}
	db, err := openDB(envOr("DB_PATH", "hnterminal.db"))
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	initPostHog()
	defer closePostHog()

	storyEmbedder = NewCachingEmbedder(initStoryEmbedder())

	c := newCache(os.Getenv("REDIS_ADDR"))
	defer c.close()
	status := &pollStatus{}
	memory := newSectionMemory()
	p := &poller{db: db, cache: c, interval: pollInterval(), depth: maxDepth, status: status, memory: memory}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	pollDone := make(chan struct{})
	go func() {
		defer close(pollDone)
		p.run(ctx)
	}()

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(metricsMiddleware)
	r.Use(securityHeaders)
	r.Get("/healthz", healthHandler)
	r.Get("/readyz", readyHandler(status))
	r.Get("/internal/metrics", metricsHandler(status))

	// Opening a section costs sectionRequestsPerOpen requests (topics + up to
	// maxPages pages), so the old burst of 6 rejected page 0 as soon as the
	// reader pressed [ or ]. Burst 30 covers five back-to-back section opens;
	// 120/min refills at 2/s, which outpaces any human tab-hopping.
	sectionLimit := newRateLimiter(sectionRatePerMinute, sectionRateBurst)
	itemLimit := newRateLimiter(30, 6)
	searchLimit := newRateLimiter(30, 6)
	faviconLimit := newRateLimiter(120, 20)
	// Feedback is a human typing a message, not a poll: one per 10s, burst 3.
	feedbackLimit := newRateLimiter(6, 3)
	r.With(rateLimitMiddleware(sectionLimit, func() { metrics.rateLimitRejects.Add(1) })).Get("/api/section/{section}", sectionHandler(db, c, memory))
	r.With(rateLimitMiddleware(sectionLimit, func() { metrics.rateLimitRejects.Add(1) })).Get("/api/topics/{section}", topicHandler(db, c, memory))
	// /api/item/{id} rate-limits cache misses only (ADR-0007): the limiter is
	// applied inside itemHandler after the Redis cache check, so cached reads
	// are free and only upstream Algolia fetches consume a token.
	r.Get("/api/item/{id}", itemHandler(c, itemLimit, func() { metrics.rateLimitRejects.Add(1) }))
	// /api/search is uncached — every request is a real Algolia hit — so it
	// keeps a dedicated middleware limiter separate from the item bucket.
	r.With(rateLimitMiddleware(searchLimit, func() { metrics.rateLimitRejects.Add(1) })).Get("/api/search", searchHandler())
	r.Get("/api/favicon/{domain}", faviconHandler(c, faviconLimit, func() { metrics.rateLimitRejects.Add(1) }))
	r.With(rateLimitMiddleware(feedbackLimit, func() { metrics.rateLimitRejects.Add(1) })).Post("/api/feedback", feedbackHandler())

	srv := &http.Server{
		Addr:              ":" + envOr("PORT", "8080"),
		Handler:           r,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("http shutdown: %v", err)
		}
	}()

	log.Printf("listening on %s", srv.Addr)
	serveErr := srv.ListenAndServe()
	stop()
	<-pollDone
	if err := serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("listen: %v", err)
	}
}

func runDatabaseCommand(command string, args []string) int {
	dbPath := envOr("DB_PATH", "hnterminal.db")
	if command == "verify-db" && len(args) == 1 {
		dbPath = args[0]
	}
	db, err := openDB(dbPath)
	if err != nil {
		log.Printf("open db: %v", err)
		return 1
	}
	defer db.Close()
	if command == "backup" {
		if len(args) != 1 {
			log.Printf("usage: /hnterminal backup /backups/file.db")
			return 2
		}
		if err := backupDatabase(db, args[0]); err != nil {
			log.Printf("backup: %v", err)
			return 1
		}
		return 0
	}
	var result string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&result); err != nil || result != "ok" {
		log.Printf("integrity check: %v (%s)", err, result)
		return 1
	}
	return 0
}

func runHealthcheck() int {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + envOr("PORT", "8080") + "/healthz")
	if err != nil || resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// SPA is served by Caddy (see deploy/shared-caddy); this header applies
		// to API responses. Keep PostHog ingestion hosts allowed when configured.
		posthogHost := os.Getenv("POSTHOG_HOST")
		if posthogHost == "" {
			posthogHost = "https://us.i.posthog.com"
		}
		connectSrc := "'self' https://cloudflareinsights.com"
		if os.Getenv("POSTHOG_API_KEY") != "" {
			connectSrc += " " + posthogHost
			// Always allow both cloud regions so a mis-set HOST still works.
			if posthogHost != "https://us.i.posthog.com" {
				connectSrc += " https://us.i.posthog.com"
			}
			if posthogHost != "https://eu.i.posthog.com" {
				connectSrc += " https://eu.i.posthog.com"
			}
		}
		w.Header().Set("Content-Security-Policy",
			fmt.Sprintf("default-src 'self'; img-src 'self' data: https://storage.ko-fi.com; style-src 'self' 'unsafe-inline' https://storage.ko-fi.com https://fonts.googleapis.com; style-src-attr 'unsafe-inline'; font-src 'self' https://fonts.gstatic.com; script-src 'self' https://storage.ko-fi.com; connect-src %s; frame-src https://ko-fi.com; child-src https://ko-fi.com; frame-ancestors 'none'", connectSrc))
		next.ServeHTTP(w, req)
	})
}

func sectionHandler(db *sql.DB, c *cache, memories ...*sectionMemory) http.HandlerFunc {
	var memory *sectionMemory
	if len(memories) > 0 {
		memory = memories[0]
	}
	return func(w http.ResponseWriter, req *http.Request) {
		sec, ok := sectionByKey(chi.URLParam(req, "section"))
		if !ok {
			writeError(w, http.StatusNotFound, "not_found", "unknown section")
			return
		}
		page, ok := sectionPageParam(req)
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid_input", "request was invalid")
			return
		}
		if b := c.getSection(req.Context(), sec.Key); b != nil {
			memory.set(sec.Key, b)
			writeSectionPage(w, b, page)
			return
		}
		value, err, _ := sectionFlights.Do(sec.Key, func() (any, error) {
			if b := c.getSection(req.Context(), sec.Key); b != nil {
				return b, nil
			}
			payload, buildErr := buildSection(req.Context(), db, sec, time.Now().Unix())
			if buildErr != nil {
				return nil, buildErr
			}
			c.setSection(req.Context(), sec.Key, payload)
			memory.set(sec.Key, payload)
			return payload, nil
		})
		if err != nil {
			if stale := memory.get(sec.Key); stale != nil {
				metrics.staleResponses.Add(1)
				log.Printf("event=stale_section section=%s", sec.Key)
				w.Header().Set("X-HNTerminal-Stale", "true")
				writeSectionPage(w, stale, page)
				return
			}
			writeUpstreamError(w, err, "story data is temporarily unavailable")
			return
		}
		writeSectionPage(w, value.([]byte), page)
	}
}

func sectionPageParam(req *http.Request) (int, bool) {
	page := 0
	if raw := req.URL.Query().Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return 0, false
		}
		page = n
	}
	if page >= maxPages {
		return 0, false
	}
	return page, true
}

func writeSectionPage(w http.ResponseWriter, payload []byte, page int) {
	var stories []Story
	if err := json.Unmarshal(payload, &stories); err != nil {
		writeError(w, http.StatusInternalServerError, "invalid_payload", "stored section data is invalid")
		return
	}
	result, err := paginateStories(stories, page)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_input", "request was invalid")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func buildSection(ctx context.Context, db *sql.DB, sec Section, now int64) ([]byte, error) {
	stories, err := assembleSection(ctx, sec.List, maxDepth)
	if err != nil {
		return nil, err
	}
	enrichStories(db, stories, now)
	return json.Marshal(stories)
}

func enrichStories(db *sql.DB, stories []Story, now int64) {
	percentiles, percentileErr := scorePercentiles(db, stories)
	if percentileErr != nil {
		log.Printf("score percentiles: %v", percentileErr)
	}
	for i := range stories {
		if percentileErr == nil {
			stories[i].Percentile = percentiles[stories[i].ID]
		}
		stories[i].Controversy = controversy(stories[i].Score, stories[i].Descendants)
		tags, err := storyTags(db, stories[i].ID)
		if err != nil {
			log.Printf("tags %d: %v", stories[i].ID, err)
		} else {
			stories[i].Tags = tags
		}
		clusterSize, err := storyClusterSize(db, stories[i].ID)
		if err != nil {
			log.Printf("cluster %d: %v", stories[i].ID, err)
		} else {
			stories[i].ClusterSize = clusterSize
		}
		vel, heat, err := storyVelocity(db, int64(stories[i].ID), stories[i].Time, now)
		if err != nil {
			log.Printf("velocity %d: %v", stories[i].ID, err)
			continue
		}
		stories[i].Velocity, stories[i].Heat = vel, heat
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
