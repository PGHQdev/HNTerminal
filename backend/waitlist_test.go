package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestWaitlistRejectsBadEmail(t *testing.T) {
	for _, email := range []string{"", "  ", "no-at-sign", "@leading", "trailing@", strings.Repeat("x", 250) + "@a.com"} {
		body, _ := json.Marshal(waitlistRequest{Email: email})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/waitlist", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		waitlistHandler()(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("email %q: status = %d, want 400", email, rec.Code)
		}
	}
}

func TestWaitlistRelaysContactBranch(t *testing.T) {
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

	body, _ := json.Marshal(waitlistRequest{
		Email:     "reader@example.com",
		Interests: []string{"rust", "ask-hn", " ", "show-hn"},
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/waitlist", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	waitlistHandler()(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body: %q", rec.Code, rec.Body.String())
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

func TestWaitlistUpstreamFailureIs502(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer upstream.Close()

	saved := feedbackFormAction
	feedbackFormAction = upstream.URL
	defer func() { feedbackFormAction = saved }()

	body, _ := json.Marshal(waitlistRequest{Email: "reader@example.com"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/waitlist", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	waitlistHandler()(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rec.Code)
	}
}
