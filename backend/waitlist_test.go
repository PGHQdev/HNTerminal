package main

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func postWaitlist(t *testing.T, db *sql.DB, body waitlistRequest) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/waitlist", strings.NewReader(string(b)))
	req.Header.Set("Content-Type", "application/json")
	waitlistHandler(db)(rec, req)
	return rec
}

func waitlistRow(t *testing.T, db *sql.DB, email string) (interests string, relayed int) {
	t.Helper()
	err := db.QueryRow(`SELECT interests, relayed FROM waitlist_signups WHERE email = ?`, email).
		Scan(&interests, &relayed)
	if err != nil {
		t.Fatalf("signup row for %s: %v", email, err)
	}
	return interests, relayed
}

func TestWaitlistRejectsBadEmail(t *testing.T) {
	db := testDB(t)
	for _, email := range []string{"", "  ", "no-at-sign", "@leading", "trailing@", strings.Repeat("x", 250) + "@a.com"} {
		rec := postWaitlist(t, db, waitlistRequest{Email: email})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("email %q: status = %d, want 400", email, rec.Code)
		}
	}
}

func TestWaitlistStoresAndRelaysContactBranch(t *testing.T) {
	var gotForm url.Values
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotForm, _ = url.ParseQuery(string(b))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	}))
	defer upstream.Close()

	saved := feedbackFormAction
	feedbackFormAction = upstream.URL
	defer func() { feedbackFormAction = saved }()

	db := testDB(t)
	rec := postWaitlist(t, db, waitlistRequest{
		Email:     "reader@example.com",
		Interests: []string{"rust", "ask-hn", " ", "show-hn"},
	})

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body: %q", rec.Code, rec.Body.String())
	}
	interests, relayed := waitlistRow(t, db, "reader@example.com")
	if interests != "rust,ask-hn,show-hn" {
		t.Errorf("stored interests = %q", interests)
	}
	if relayed != 1 {
		t.Errorf("relayed = %d, want 1", relayed)
	}
	if gotForm.Get(feedbackEntryType) != "contact" {
		t.Errorf("type entry = %q, want contact", gotForm.Get(feedbackEntryType))
	}
	if gotForm.Get(feedbackEntryEmail) != "reader@example.com" {
		t.Errorf("email entry = %q", gotForm.Get(feedbackEntryEmail))
	}
	want := "waitlist: hackernews alerts | interests: rust, ask-hn, show-hn"
	if gotForm.Get(feedbackEntryContactMsg) != want {
		t.Errorf("contact_message entry = %q, want %q", gotForm.Get(feedbackEntryContactMsg), want)
	}
	if gotForm.Get(feedbackEntrySource) != "hnterminal-web" {
		t.Errorf("source entry = %q", gotForm.Get(feedbackEntrySource))
	}
}

func TestWaitlistSurvivesRelayOutage(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer upstream.Close()

	saved := feedbackFormAction
	feedbackFormAction = upstream.URL
	defer func() { feedbackFormAction = saved }()

	db := testDB(t)
	rec := postWaitlist(t, db, waitlistRequest{Email: "reader@example.com"})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (signup is durable even when the Form relay fails)", rec.Code)
	}
	if _, relayed := waitlistRow(t, db, "reader@example.com"); relayed != 0 {
		t.Errorf("relayed = %d, want 0", relayed)
	}
}

func TestWaitlistDedupesEmailCaseInsensitively(t *testing.T) {
	relayCount := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		relayCount++
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	saved := feedbackFormAction
	feedbackFormAction = upstream.URL
	defer func() { feedbackFormAction = saved }()

	db := testDB(t)
	for _, email := range []string{"reader@example.com", "Reader@Example.com"} {
		if rec := postWaitlist(t, db, waitlistRequest{Email: email}); rec.Code != http.StatusNoContent {
			t.Fatalf("email %q: status = %d, want 204", email, rec.Code)
		}
	}
	var rows int
	if err := db.QueryRow(`SELECT count(*) FROM waitlist_signups`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Errorf("signup rows = %d, want 1", rows)
	}
	if relayCount != 1 {
		t.Errorf("relay count = %d, want 1 (duplicates must not re-post to the Form)", relayCount)
	}
}

func TestWaitlistDropsInterestsOutsideTheVocabulary(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	saved := feedbackFormAction
	feedbackFormAction = upstream.URL
	defer func() { feedbackFormAction = saved }()

	db := testDB(t)
	rec := postWaitlist(t, db, waitlistRequest{
		Email: "reader@example.com",
		Interests: []string{
			"=HYPERLINK(\"http://evil.example\",\"click\")", // spreadsheet formula
			"+1", "@sum", "-2",
			"not-a-tag", "  RUST  ", "rust", "ask-hn",
		},
	})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	// "  RUST  " normalizes onto "rust" and dedupes against it.
	if interests, _ := waitlistRow(t, db, "reader@example.com"); interests != "rust,ask-hn" {
		t.Errorf("stored interests = %q, want %q", interests, "rust,ask-hn")
	}
}

func TestWaitlistRetriesRelayAfterOutage(t *testing.T) {
	var gotForm url.Values
	up := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if up == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		b, _ := io.ReadAll(r.Body)
		gotForm, _ = url.ParseQuery(string(b))
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	saved := feedbackFormAction
	feedbackFormAction = upstream.URL
	defer func() { feedbackFormAction = saved }()

	db := testDB(t)
	postWaitlist(t, db, waitlistRequest{Email: "reader@example.com", Interests: []string{"rust"}})
	if _, relayed := waitlistRow(t, db, "reader@example.com"); relayed != 0 {
		t.Fatalf("relayed = %d after the outage, want 0", relayed)
	}

	// Same email again once the Form is back. The stored row is authoritative,
	// so the retry carries the original picks, not this submit's.
	up = 1
	if rec := postWaitlist(t, db, waitlistRequest{Email: "reader@example.com", Interests: []string{"python"}}); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	interests, relayed := waitlistRow(t, db, "reader@example.com")
	if relayed != 1 {
		t.Errorf("relayed = %d after the retry, want 1", relayed)
	}
	if interests != "rust" {
		t.Errorf("stored interests = %q, want %q", interests, "rust")
	}
	want := "waitlist: hackernews alerts | interests: rust"
	if gotForm.Get(feedbackEntryContactMsg) != want {
		t.Errorf("contact_message entry = %q, want %q", gotForm.Get(feedbackEntryContactMsg), want)
	}
}
