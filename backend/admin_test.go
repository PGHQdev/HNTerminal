package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func TestAdminSessionRoundTrips(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	token := mintAdminSession("hunter2", now.Add(adminSessionTTL))
	if !validAdminSession("hunter2", token, now) {
		t.Fatal("a freshly minted token must validate")
	}
}

func TestAdminSessionRejectsBadTokens(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	good := mintAdminSession("hunter2", now.Add(adminSessionTTL))
	// flipMAC changes one character of the signature. Mutating toward a fixed
	// character would be a no-op whenever the MAC already carries it there.
	flipMAC := func(token string) string {
		exp, sig, _ := strings.Cut(token, ".")
		if sig[0] == '0' {
			return exp + ".1" + sig[1:]
		}
		return exp + ".0" + sig[1:]
	}

	cases := map[string]struct {
		secret string
		token  string
		at     time.Time
	}{
		"wrong secret":       {"letmein", good, now},
		"empty":              {"hunter2", "", now},
		"no separator":       {"hunter2", "9999999999", now},
		"tampered mac":       {"hunter2", flipMAC(good), now},
		"tampered expiry":    {"hunter2", "9999999999." + good[len(good)-64:], now},
		"non-numeric expiry": {"hunter2", "later." + adminSessionMAC("hunter2", "later"), now},
		"expired":            {"hunter2", good, now.Add(adminSessionTTL + time.Second)},
	}
	for name, c := range cases {
		if validAdminSession(c.secret, c.token, c.at) {
			t.Errorf("%s: token must be rejected", name)
		}
	}
}

// adminRouter builds a router the way main.go does, for the given secret.
func adminRouter(t *testing.T, secret string) chi.Router {
	t.Helper()
	r := chi.NewRouter()
	registerAdminRoutes(r, testDB(t), &pollStatus{}, secret)
	return r
}

func TestAdminRoutesUnregisteredWithoutSecret(t *testing.T) {
	rec := httptest.NewRecorder()
	adminRouter(t, "").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 when ADMIN_PWD is unset", rec.Code)
	}
}

// adminLogin posts the password and returns the response recorder.
func adminLogin(t *testing.T, r chi.Router, password string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{"password": {password}}
	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestAdminLoginRejectsWrongPassword(t *testing.T) {
	rec := adminLogin(t, adminRouter(t, "hunter2"), "letmein")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/html; charset=utf-8", ct)
	}
	if cookies := rec.Result().Cookies(); len(cookies) != 0 {
		t.Errorf("a failed login set %d cookies, want 0", len(cookies))
	}
}

func TestAdminLoginSetsSessionCookie(t *testing.T) {
	rec := adminLogin(t, adminRouter(t, "hunter2"), "hunter2")
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", rec.Code)
	}
	var session *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == adminSessionCookie {
			session = c
		}
	}
	if session == nil {
		t.Fatal("no session cookie was set")
	}
	if !session.HttpOnly || session.SameSite != http.SameSiteStrictMode || session.Path != "/api/admin" {
		t.Errorf("cookie attributes = HttpOnly:%v SameSite:%v Path:%q",
			session.HttpOnly, session.SameSite, session.Path)
	}
	if !validAdminSession("hunter2", session.Value, time.Now()) {
		t.Error("the cookie value is not a valid session token")
	}
}

// adminGet fetches a path, optionally carrying a session cookie value.
func adminGet(t *testing.T, r chi.Router, path, session string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if session != "" {
		req.AddCookie(&http.Cookie{Name: adminSessionCookie, Value: session})
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestAdminPageShowsLoginFormWithoutCookie(t *testing.T) {
	rec := adminGet(t, adminRouter(t, "hunter2"), "/api/admin", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `name="password"`) {
		t.Error("the login form is missing")
	}
	if strings.Contains(body, "sign out") {
		t.Error("the dashboard rendered without a session")
	}
	if rec.Header().Get("X-Robots-Tag") != "noindex" {
		t.Errorf("X-Robots-Tag = %q, want noindex", rec.Header().Get("X-Robots-Tag"))
	}
}

func TestAdminPageRejectsTamperedAndExpiredCookies(t *testing.T) {
	r := adminRouter(t, "hunter2")
	good := mintAdminSession("hunter2", time.Now().Add(adminSessionTTL))
	exp, sig, _ := strings.Cut(good, ".")
	tampered := exp + ".0" + sig[1:]
	if sig[0] == '0' {
		tampered = exp + ".1" + sig[1:]
	}
	for name, token := range map[string]string{
		"tampered": tampered,
		"expired":  mintAdminSession("hunter2", time.Now().Add(-time.Minute)),
		"foreign":  mintAdminSession("letmein", time.Now().Add(adminSessionTTL)),
	} {
		body := adminGet(t, r, "/api/admin", token).Body.String()
		if !strings.Contains(body, `name="password"`) {
			t.Errorf("%s cookie: expected the login form", name)
		}
	}
}

func TestAdminLogoutClearsTheCookie(t *testing.T) {
	r := adminRouter(t, "hunter2")
	req := httptest.NewRequest(http.MethodPost, "/api/admin/logout", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	for _, c := range rec.Result().Cookies() {
		if c.Name == adminSessionCookie && c.MaxAge >= 0 {
			t.Errorf("logout left the cookie alive: MaxAge = %d", c.MaxAge)
		}
	}
}

func TestAdminLogoutSetsNoindex(t *testing.T) {
	r := adminRouter(t, "hunter2")
	req := httptest.NewRequest(http.MethodPost, "/api/admin/logout", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if got := rec.Header().Get("X-Robots-Tag"); got != "noindex" {
		t.Errorf("X-Robots-Tag = %q, want noindex", got)
	}
}
