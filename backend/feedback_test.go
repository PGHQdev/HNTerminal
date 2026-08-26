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

func TestFeedbackRejectsEmptyMessage(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/feedback", strings.NewReader(`{"message":"  "}`))
	req.Header.Set("Content-Type", "application/json")
	feedbackHandler()(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestFeedbackRejectsOversizeMessage(t *testing.T) {
	body, _ := json.Marshal(feedbackRequest{Message: strings.Repeat("x", feedbackMaxMessage+1)})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/feedback", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	feedbackHandler()(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestFeedbackRelaysToGoogleForm(t *testing.T) {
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

	body, _ := json.Marshal(feedbackRequest{
		Message: "add a compact mode",
		Section: "top",
		Layout:  "split-reader",
		Theme:   "akihabara",
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/feedback", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	feedbackHandler()(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body: %q", rec.Code, rec.Body.String())
	}
	if gotForm.Get("entry.1133724148") != "feature_request" {
		t.Errorf("type entry = %q, want feature_request", gotForm.Get("entry.1133724148"))
	}
	if gotForm.Get("entry.3283914") != "add a compact mode" {
		t.Errorf("request entry = %q", gotForm.Get("entry.3283914"))
	}
	if gotForm.Get("entry.428594598") != "top" {
		t.Errorf("section entry = %q", gotForm.Get("entry.428594598"))
	}
	if gotForm.Get("entry.91425066") != "hnterminal-web" {
		t.Errorf("source entry = %q", gotForm.Get("entry.91425066"))
	}
}

func TestFeedbackUpstreamFailureIs502(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer upstream.Close()

	saved := feedbackFormAction
	feedbackFormAction = upstream.URL
	defer func() { feedbackFormAction = saved }()

	body, _ := json.Marshal(feedbackRequest{Message: "hello"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/feedback", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	feedbackHandler()(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rec.Code)
	}
}

// postFeedback drives the handler against a stub Form endpoint and reports
// the status the caller would see.
func postFeedback(t *testing.T, action string) int {
	t.Helper()
	saved := feedbackFormAction
	feedbackFormAction = action
	defer func() { feedbackFormAction = saved }()

	body, _ := json.Marshal(feedbackRequest{Message: "hello"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/feedback", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	feedbackHandler()(rec, req)
	return rec.Code
}

// A form restricted to signed-in users redirects to the account host, and the
// client follows it to a 200 that recorded nothing.
func TestFeedbackRejectsSignInRedirect(t *testing.T) {
	signIn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<html>sign in to continue</html>"))
	}))
	defer signIn.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, signIn.URL, http.StatusFound)
	}))
	defer upstream.Close()

	if code := postFeedback(t, upstream.URL); code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 (a redirect off the form host recorded nothing)", code)
	}
}

// A refused submission comes back as the form page itself, carrying the
// question payload, under a 200.
func TestFeedbackRejectsReservedFormPage(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<html><form><input type="hidden" ` + formPageMarker + ` value="53697713072"></form></html>`))
	}))
	defer upstream.Close()

	if code := postFeedback(t, upstream.URL); code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 (the form page came back, not the confirmation)", code)
	}
}
