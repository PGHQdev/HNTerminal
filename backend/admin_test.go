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

func TestCacheHitRate(t *testing.T) {
	cases := []struct {
		hits, misses int64
		want         float64
	}{
		{0, 0, 0},
		{3, 1, 75},
		{1, 0, 100},
		{0, 4, 0},
	}
	for _, c := range cases {
		if got := cacheHitRate(c.hits, c.misses); got != c.want {
			t.Errorf("cacheHitRate(%d, %d) = %v, want %v", c.hits, c.misses, got, c.want)
		}
	}
}

func TestLoadAdminWaitlistCountsAndOrders(t *testing.T) {
	db := testDB(t)
	for _, row := range []struct {
		email   string
		relayed int
		created int64
	}{
		{"first@example.com", 1, 100},
		{"second@example.com", 0, 200},
		{"third@example.com", 0, 300},
	} {
		if _, err := db.Exec(`INSERT INTO waitlist_signups (email, interests, relayed, created_at)
			VALUES (?, 'rust', ?, ?)`, row.email, row.relayed, row.created); err != nil {
			t.Fatal(err)
		}
	}

	panel, err := loadAdminWaitlist(db, 2)
	if err != nil {
		t.Fatal(err)
	}
	if panel.Total != 3 {
		t.Errorf("Total = %d, want 3", panel.Total)
	}
	if panel.Unrelayed != 2 {
		t.Errorf("Unrelayed = %d, want 2", panel.Unrelayed)
	}
	if len(panel.Recent) != 2 {
		t.Fatalf("Recent = %d rows, want 2 (the limit)", len(panel.Recent))
	}
	if panel.Recent[0].Email != "third@example.com" {
		t.Errorf("Recent[0] = %q, want the newest signup", panel.Recent[0].Email)
	}
	if panel.Recent[0].Relayed {
		t.Error("Recent[0].Relayed = true, want false")
	}
}

func TestLoadAdminContentCountsRecentStories(t *testing.T) {
	db := testDB(t)
	now := time.Unix(1_700_000_000, 0)
	old := now.Add(-48 * time.Hour).Unix()
	fresh := now.Add(-time.Hour).Unix()

	if err := recordStory(db, Story{ID: 1, Title: "old", Type: "story"}, old); err != nil {
		t.Fatal(err)
	}
	if err := recordStory(db, Story{ID: 2, Title: "new", Type: "story"}, fresh); err != nil {
		t.Fatal(err)
	}
	// recordStory tags untitled stories "other" via classifyStory's fallback;
	// clear that before installing the fixture tags below so it doesn't tie
	// with rust for the top spot.
	if _, err := db.Exec(`DELETE FROM story_tags`); err != nil {
		t.Fatal(err)
	}
	// rust on both stories, python on one, so the ordering by count is tested
	// rather than the tie-break.
	for _, pair := range []struct {
		id  int
		tag string
	}{{1, "rust"}, {2, "rust"}, {2, "python"}} {
		if _, err := db.Exec(`INSERT INTO story_tags (story_id, tag) VALUES (?, ?)`, pair.id, pair.tag); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO story_clusters (story_id, cluster_size) VALUES (1, 3)`); err != nil {
		t.Fatal(err)
	}

	panel, err := loadAdminContent(db, now)
	if err != nil {
		t.Fatal(err)
	}
	if panel.Stories != 2 {
		t.Errorf("Stories = %d, want 2", panel.Stories)
	}
	if panel.StoriesLast24h != 1 {
		t.Errorf("StoriesLast24h = %d, want 1", panel.StoriesLast24h)
	}
	if panel.Clusters != 1 {
		t.Errorf("Clusters = %d, want 1", panel.Clusters)
	}
	if len(panel.TopTags) != 2 {
		t.Fatalf("TopTags = %d, want 2", len(panel.TopTags))
	}
	if panel.TopTags[0].Tag != "rust" || panel.TopTags[0].Count != 2 {
		t.Errorf("TopTags[0] = %+v, want rust with count 2", panel.TopTags[0])
	}
}

func TestLoadAdminRuntimeFormatsPollAge(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)

	never := loadAdminRuntime(&pollStatus{}, now)
	if never.PollAge != "never" {
		t.Errorf("PollAge with no successful poll = %q, want %q", never.PollAge, "never")
	}

	status := &pollStatus{}
	status.LastSuccess = now.Add(-90 * time.Second)
	recent := loadAdminRuntime(status, now)
	if recent.PollAge != "1m30s" {
		t.Errorf("PollAge = %q, want %q", recent.PollAge, "1m30s")
	}
}

func TestAdminDashboardRendersPanels(t *testing.T) {
	db := testDB(t)
	if _, err := db.Exec(`INSERT INTO waitlist_signups (email, interests, relayed, created_at)
		VALUES ('reader@example.com', 'rust,llm', 0, 1700000000)`); err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	registerAdminRoutes(r, db, &pollStatus{}, "hunter2")

	session := mintAdminSession("hunter2", time.Now().Add(adminSessionTTL))
	body := adminGet(t, r, "/api/admin", session).Body.String()

	for _, want := range []string{
		"reader@example.com", "rust,llm", "waitlist", "runtime", "content", "sign out",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the dashboard is missing %q", want)
		}
	}
	if strings.Contains(body, `name="password"`) {
		t.Error("the login form rendered for an authenticated request")
	}
}

func TestCSVSafeNeutralizesFormulas(t *testing.T) {
	cases := map[string]string{
		"":                    "",
		"reader@example.com":  "reader@example.com",
		"rust,llm":            "rust,llm",
		`=HYPERLINK("x","y")`: `'=HYPERLINK("x","y")`,
		"+1@example.com":      "'+1@example.com",
		"-2@example.com":      "'-2@example.com",
		"@sum":                "'@sum",
		"\tlead":              "'\tlead",
		"\rlead":              "'\rlead",
	}
	for in, want := range cases {
		if got := csvSafe(in); got != want {
			t.Errorf("csvSafe(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAdminWaitlistCSVRequiresASession(t *testing.T) {
	rec := adminGet(t, adminRouter(t, "hunter2"), "/api/admin/waitlist.csv", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "@") {
		t.Error("the unauthenticated response leaked signup data")
	}
}

func TestAdminWaitlistCSVExportsEveryRow(t *testing.T) {
	db := testDB(t)
	for _, email := range []string{
		"reader@example.com",
		`=HYPERLINK("http://evil","click")@a.com`,
	} {
		if _, err := db.Exec(`INSERT INTO waitlist_signups (email, interests, relayed, created_at)
			VALUES (?, 'rust', 0, 1700000000)`, email); err != nil {
			t.Fatal(err)
		}
	}
	r := chi.NewRouter()
	registerAdminRoutes(r, db, &pollStatus{}, "hunter2")

	session := mintAdminSession("hunter2", time.Now().Add(adminSessionTTL))
	rec := adminGet(t, r, "/api/admin/waitlist.csv", session)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("Content-Type = %q, want text/csv", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, `filename="waitlist.csv"`) {
		t.Errorf("Content-Disposition = %q", cd)
	}

	lines := strings.Split(strings.TrimSpace(rec.Body.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want a header plus 2 rows: %q", len(lines), rec.Body.String())
	}
	if !strings.HasPrefix(lines[0], "email,interests,signed_up_at,relayed") {
		t.Errorf("header = %q", lines[0])
	}
	if !strings.Contains(rec.Body.String(), `'=HYPERLINK`) {
		t.Error("the formula-shaped email was not neutralized")
	}
}

func TestAdminDashboardEscapesSignupData(t *testing.T) {
	db := testDB(t)
	if _, err := db.Exec(`INSERT INTO waitlist_signups (email, interests, relayed, created_at)
		VALUES ('<script>alert(1)</script>@example.com', '', 0, 1700000000)`); err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	registerAdminRoutes(r, db, &pollStatus{}, "hunter2")

	session := mintAdminSession("hunter2", time.Now().Add(adminSessionTTL))
	body := adminGet(t, r, "/api/admin", session).Body.String()
	// The negative assertion alone would also pass if the row never rendered,
	// so prove it reached the page in escaped form first.
	if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;@example.com") {
		t.Fatal("the signup row did not render in escaped form")
	}
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Error("signup data reached the page unescaped")
	}
}
