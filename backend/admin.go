package main

// The admin dashboard is a single server-rendered page behind one shared
// password. It lives under /api/admin because Caddy proxies only /api/*, and
// because the service worker's navigation fallback denylists that prefix; a
// page at /admin would be answered from the precached SPA shell instead.

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	_ "embed"
	"encoding/csv"
	"encoding/hex"
	"html/template"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	adminSessionCookie = "admin_session"
	adminSessionTTL    = 12 * time.Hour
)

// adminSessionMAC keys the signature on sha256(secret), so rotating ADMIN_PWD
// invalidates every live session and no second secret has to be configured.
func adminSessionMAC(secret, expiry string) string {
	key := sha256.Sum256([]byte(secret))
	mac := hmac.New(sha256.New, key[:])
	mac.Write([]byte(expiry))
	return hex.EncodeToString(mac.Sum(nil))
}

// mintAdminSession returns "<expiry-unix>.<hex mac>". The MAC covers the
// expiry, so a client cannot extend its own session.
func mintAdminSession(secret string, expiry time.Time) string {
	exp := strconv.FormatInt(expiry.Unix(), 10)
	return exp + "." + adminSessionMAC(secret, exp)
}

func validAdminSession(secret, value string, now time.Time) bool {
	exp, sig, ok := strings.Cut(value, ".")
	if !ok {
		return false
	}
	if !hmac.Equal([]byte(sig), []byte(adminSessionMAC(secret, exp))) {
		return false
	}
	unix, err := strconv.ParseInt(exp, 10, 64)
	if err != nil {
		return false
	}
	return now.Unix() < unix
}

//go:embed admin.html
var adminTemplateSource string

var adminTemplate = template.Must(template.New("admin").Parse(adminTemplateSource))

// adminView is the template's data.
type adminView struct {
	Authed   bool
	Failed   bool
	Waitlist adminWaitlistPanel
	Content  adminContentPanel
	Runtime  adminRuntimePanel
}

// registerAdminRoutes wires the dashboard. An empty secret leaves every route
// unregistered, so a missing ADMIN_PWD gives 404 rather than an open page.
//
// The four routes are grouped under one chi sub-router so that noindex and
// auth are applied once, as middleware, instead of hand-repeated per
// handler. noindexMiddleware wraps the whole group, so it also covers
// responses a handler never runs: the 429 the login limiter writes, and
// chi's 405 for an unsupported method on any of these paths.
func registerAdminRoutes(r chi.Router, db *sql.DB, status *pollStatus, secret string) {
	if secret == "" {
		log.Print("admin: ADMIN_PWD is unset; /api/admin is disabled")
		return
	}
	// The login route faces the public internet, so it is metered far tighter
	// than the read routes behind the cookie.
	loginLimit := newRateLimiter(5, 5)
	r.Route("/api/admin", func(admin chi.Router) {
		admin.Use(noindexMiddleware)
		// GET /api/admin renders the login form rather than a 401 when
		// unauthenticated, which auth middleware can't express cleanly, so
		// it keeps its own inline check instead of adminAuthMiddleware.
		admin.Get("/", adminPageHandler(db, status, secret))
		admin.With(rateLimitMiddlewareKeyed(loginLimit, adminLoginClientKey, func() { metrics.rateLimitRejects.Add(1) })).
			Post("/login", adminLoginHandler(secret))
		admin.Post("/logout", adminLogoutHandler())
		admin.With(adminAuthMiddleware(secret)).Get("/waitlist.csv", adminWaitlistCSVHandler(db))
	})
}

// noindexMiddleware marks every admin response, success or error, so a
// route added later can't ship without the header just because a handler
// forgot to set it by hand.
func noindexMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex")
		next.ServeHTTP(w, req)
	})
}

// adminAuthMiddleware rejects a request with no valid session before its
// handler runs. It is not used on GET /api/admin, which renders the login
// form instead of a 401 when unauthenticated.
func adminAuthMiddleware(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if !adminAuthed(secret, req) {
				writeError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
				return
			}
			next.ServeHTTP(w, req)
		})
	}
}

func adminAuthed(secret string, req *http.Request) bool {
	c, err := req.Cookie(adminSessionCookie)
	if err != nil {
		return false
	}
	return validAdminSession(secret, c.Value, time.Now())
}

// adminLoginClientKey keys the login rate limiter. It must not reuse
// requestClientKey: that function trusts the leftmost X-Forwarded-For entry
// once RemoteAddr looks like a trusted local proxy, which in the Docker
// deployment (backend behind Caddy on a private bridge network) is always
// true. Caddy appends the real client IP rather than replacing whatever the
// client sent, so the leftmost entry is attacker-controlled, and rotating it
// gets a fresh rate-limit bucket on every request.
//
// This resolves the key in order:
//
//  1. CF-Connecting-IP, when present and a valid IP. Cloudflare overwrites
//     this header on every request it proxies, so a client cannot set it.
//  2. Otherwise the rightmost X-Forwarded-For entry, when valid: that is the
//     hop the trusted local proxy (Caddy) appended, not anything the client
//     wrote. It is tried only after CF-Connecting-IP because the real chain
//     is client -> Cloudflare -> Caddy -> backend, so the rightmost entry is
//     a Cloudflare edge IP rather than the client's.
//  3. Otherwise the host part of RemoteAddr.
//
// Steps 1 and 2 are trusted only when RemoteAddr itself looks like a trusted
// proxy, exactly like requestClientKey, so a direct connection from an
// untrusted address can't supply its own key through either header.
//
// Residual exposure: an attacker who reaches the origin IP directly,
// bypassing Cloudflare, can still forge CF-Connecting-IP, since nothing
// downstream of Cloudflare re-checks it. Closing that needs the origin
// firewalled to Cloudflare's IP ranges, which is a deployment change, not a
// code one.
func adminLoginClientKey(req *http.Request) string {
	remoteHost := req.RemoteAddr
	if host, _, err := net.SplitHostPort(req.RemoteAddr); err == nil {
		remoteHost = host
	}
	ip := net.ParseIP(remoteHost)
	if ip == nil || !isTrustedProxy(ip) {
		return remoteHost
	}
	if cf := strings.TrimSpace(req.Header.Get("CF-Connecting-IP")); cf != "" {
		if net.ParseIP(cf) != nil {
			return cf
		}
	}
	if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		last := strings.TrimSpace(parts[len(parts)-1])
		if net.ParseIP(last) != nil {
			return last
		}
	}
	return remoteHost
}

// adminCookieSecure marks the cookie Secure in production without breaking
// http://localhost during development, where a Secure cookie is never sent.
func adminCookieSecure(req *http.Request) bool {
	return req.TLS != nil || req.Header.Get("X-Forwarded-Proto") == "https"
}

// renderAdmin writes the status itself, because a header set after
// WriteHeader is silently dropped.
func renderAdmin(w http.ResponseWriter, status int, view adminView) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// The entire page is confidential signup data once authenticated, and
	// the edge sets no Cache-Control for /api/*, so this has to be explicit.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := adminTemplate.ExecuteTemplate(w, "page", view); err != nil {
		log.Printf("admin: render: %v", err)
	}
}

func adminPageHandler(db *sql.DB, status *pollStatus, secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if !adminAuthed(secret, req) {
			renderAdmin(w, http.StatusOK, adminView{})
			return
		}
		now := time.Now()
		waitlist, err := loadAdminWaitlist(db, adminRecentSignups)
		if err != nil {
			log.Printf("admin: load waitlist: %v", err)
			writeError(w, http.StatusInternalServerError, "internal", "could not load the dashboard")
			return
		}
		content, err := loadAdminContent(db, now)
		if err != nil {
			log.Printf("admin: load content: %v", err)
			writeError(w, http.StatusInternalServerError, "internal", "could not load the dashboard")
			return
		}
		renderAdmin(w, http.StatusOK, adminView{
			Authed:   true,
			Waitlist: waitlist,
			Content:  content,
			Runtime:  loadAdminRuntime(status, now),
		})
	}
}

func adminLoginHandler(secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_input", "request was invalid")
			return
		}
		if subtle.ConstantTimeCompare([]byte(req.PostFormValue("password")), []byte(secret)) != 1 {
			log.Print("admin: failed login")
			renderAdmin(w, http.StatusUnauthorized, adminView{Failed: true})
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     adminSessionCookie,
			Value:    mintAdminSession(secret, time.Now().Add(adminSessionTTL)),
			Path:     "/api/admin",
			HttpOnly: true,
			Secure:   adminCookieSecure(req),
			SameSite: http.SameSiteStrictMode,
			MaxAge:   int(adminSessionTTL.Seconds()),
		})
		http.Redirect(w, req, "/api/admin", http.StatusSeeOther)
	}
}

const adminRecentSignups = 50

type adminWaitlistRow struct {
	Email     string
	Interests string
	CreatedAt time.Time
	Relayed   bool
}

type adminWaitlistPanel struct {
	Total     int
	Unrelayed int
	// Rows holds adminRecentSignups rows for the page, or every signup when
	// loadAdminWaitlist is called with a negative limit for the CSV export.
	Rows []adminWaitlistRow
}

type adminTagCount struct {
	Tag   string
	Count int
}

type adminContentPanel struct {
	Stories        int
	StoriesLast24h int
	Clusters       int
	TopTags        []adminTagCount
}

type adminRuntimePanel struct {
	Requests          int64
	Responses2xx      int64
	Responses4xx      int64
	Responses5xx      int64
	RateLimitRejects  int64
	CacheHits         int64
	CacheMisses       int64
	CacheHitRate      float64
	UpstreamRequests  int64
	UpstreamErrors    int64
	UpstreamLatencyMS int64
	PollAge           string
	LastPollError     string
}

// loadAdminWaitlist loads the waitlist panel. limit bounds Rows to that many
// most-recent signups; a negative limit means unbounded (SQL's LIMIT -1),
// which the CSV export uses to carry every row instead of the page's 50.
func loadAdminWaitlist(db *sql.DB, limit int) (adminWaitlistPanel, error) {
	var panel adminWaitlistPanel
	if err := db.QueryRow(`SELECT count(*), coalesce(sum(relayed = 0), 0) FROM waitlist_signups`).
		Scan(&panel.Total, &panel.Unrelayed); err != nil {
		return panel, err
	}
	rows, err := db.Query(`SELECT email, interests, created_at, relayed
		FROM waitlist_signups ORDER BY created_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return panel, err
	}
	defer rows.Close()
	for rows.Next() {
		var row adminWaitlistRow
		var created int64
		var relayed int
		if err := rows.Scan(&row.Email, &row.Interests, &created, &relayed); err != nil {
			return panel, err
		}
		row.CreatedAt = time.Unix(created, 0).UTC()
		row.Relayed = relayed == 1
		panel.Rows = append(panel.Rows, row)
	}
	return panel, rows.Err()
}

func loadAdminContent(db *sql.DB, now time.Time) (adminContentPanel, error) {
	var panel adminContentPanel
	if err := db.QueryRow(`SELECT count(*) FROM stories`).Scan(&panel.Stories); err != nil {
		return panel, err
	}
	// first_seen_at carries no index, so this is a full scan. That is
	// acceptable at the current table size; see the design's known limitation.
	if err := db.QueryRow(`SELECT count(*) FROM stories WHERE first_seen_at >= ?`,
		now.Add(-24*time.Hour).Unix()).Scan(&panel.StoriesLast24h); err != nil {
		return panel, err
	}
	if err := db.QueryRow(`SELECT count(*) FROM story_clusters`).Scan(&panel.Clusters); err != nil {
		return panel, err
	}
	rows, err := db.Query(`SELECT tag, count(*) AS n FROM story_tags
		GROUP BY tag ORDER BY n DESC, tag ASC LIMIT 10`)
	if err != nil {
		return panel, err
	}
	defer rows.Close()
	for rows.Next() {
		var tag adminTagCount
		if err := rows.Scan(&tag.Tag, &tag.Count); err != nil {
			return panel, err
		}
		panel.TopTags = append(panel.TopTags, tag)
	}
	return panel, rows.Err()
}

func cacheHitRate(hits, misses int64) float64 {
	total := hits + misses
	if total == 0 {
		return 0
	}
	return float64(hits) / float64(total) * 100
}

func loadAdminRuntime(status *pollStatus, now time.Time) adminRuntimePanel {
	upstream := upstreamStatsValue()
	poll := status.snapshot()
	panel := adminRuntimePanel{
		Requests:          metrics.requests.Load(),
		Responses2xx:      metrics.responses2xx.Load(),
		Responses4xx:      metrics.responses4xx.Load(),
		Responses5xx:      metrics.responses5xx.Load(),
		RateLimitRejects:  metrics.rateLimitRejects.Load(),
		CacheHits:         metrics.cacheHits.Load(),
		CacheMisses:       metrics.cacheMisses.Load(),
		UpstreamRequests:  upstream.requests,
		UpstreamErrors:    upstream.errors,
		UpstreamLatencyMS: upstream.latencyMillis,
		PollAge:           "never",
		LastPollError:     poll.LastError,
	}
	panel.CacheHitRate = cacheHitRate(panel.CacheHits, panel.CacheMisses)
	if !poll.LastSuccess.IsZero() {
		panel.PollAge = now.Sub(poll.LastSuccess).Round(time.Second).String()
	}
	return panel
}

// csvSafe defuses spreadsheet formula injection. Signup emails are
// attacker-controlled and only checked for an "@" past the first character, so
// a value like =HYPERLINK(...)@a.com reaches this file and would execute when
// the export opens in Sheets or Excel.
func csvSafe(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

func adminWaitlistCSVHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		// Auth is enforced by adminAuthMiddleware, which wraps this route.
		// The export carries every signup, not the 50 the page lists: its
		// purpose is to move the whole list somewhere else.
		panel, err := loadAdminWaitlist(db, -1)
		if err != nil {
			log.Printf("admin: load waitlist for csv: %v", err)
			writeError(w, http.StatusInternalServerError, "internal", "could not build the export")
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="waitlist.csv"`)
		// The export is a full dump of confidential signup emails.
		w.Header().Set("Cache-Control", "no-store")
		out := csv.NewWriter(w)
		defer out.Flush()
		if err := out.Write([]string{"email", "interests", "signed_up_at", "relayed"}); err != nil {
			log.Printf("admin: write csv header: %v", err)
			return
		}
		for _, row := range panel.Rows {
			record := []string{
				csvSafe(row.Email),
				csvSafe(row.Interests),
				row.CreatedAt.Format(time.RFC3339),
				strconv.FormatBool(row.Relayed),
			}
			if err := out.Write(record); err != nil {
				log.Printf("admin: write csv row: %v", err)
				return
			}
		}
	}
}

func adminLogoutHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name:     adminSessionCookie,
			Value:    "",
			Path:     "/api/admin",
			HttpOnly: true,
			Secure:   adminCookieSecure(req),
			SameSite: http.SameSiteStrictMode,
			MaxAge:   -1,
		})
		http.Redirect(w, req, "/api/admin", http.StatusSeeOther)
	}
}
