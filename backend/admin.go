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
	"encoding/hex"
	"html/template"
	"log"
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

// adminView is the template's data. Task 3 adds the panel fields.
type adminView struct {
	Authed bool
	Failed bool
}

// registerAdminRoutes wires the dashboard. An empty secret leaves every route
// unregistered, so a missing ADMIN_PWD gives 404 rather than an open page.
func registerAdminRoutes(r chi.Router, db *sql.DB, status *pollStatus, secret string) {
	if secret == "" {
		log.Print("admin: ADMIN_PWD is unset; /api/admin is disabled")
		return
	}
	// The login route faces the public internet, so it is metered far tighter
	// than the read routes behind the cookie.
	loginLimit := newRateLimiter(5, 5)
	r.Get("/api/admin", adminPageHandler(db, status, secret))
	r.With(rateLimitMiddleware(loginLimit, func() { metrics.rateLimitRejects.Add(1) })).
		Post("/api/admin/login", adminLoginHandler(secret))
	r.Post("/api/admin/logout", adminLogoutHandler())
}

func adminAuthed(secret string, req *http.Request) bool {
	c, err := req.Cookie(adminSessionCookie)
	if err != nil {
		return false
	}
	return validAdminSession(secret, c.Value, time.Now())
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
	w.WriteHeader(status)
	if err := adminTemplate.ExecuteTemplate(w, "page", view); err != nil {
		log.Printf("admin: render: %v", err)
	}
}

func adminPageHandler(db *sql.DB, status *pollStatus, secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex")
		if !adminAuthed(secret, req) {
			renderAdmin(w, http.StatusOK, adminView{})
			return
		}
		renderAdmin(w, http.StatusOK, adminView{Authed: true})
	}
}

func adminLoginHandler(secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex")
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

func adminLogoutHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex")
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
