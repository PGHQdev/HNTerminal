package main

// Feature-request relay → Google Forms. The durable store is the owner's
// Google Form responses (spreadsheet export + email notification for free),
// so the backend stays stateless: validate, bound, forward. A PostHog
// backend event doubles as the analytics signal.
//
// Entry ids are Google-assigned per question and stable across field
// renames. The form ("HNTerminal") is a 3-branch router: the `type`
// multiple-choice picks feature_request | contact | feedback, and each
// branch's required fields are only validated when that branch is visited —
// verified with live test submissions 2026-08-03.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

const (
	feedbackMaxMessage = 2000

	// formPageMarker is the hidden field Google emits once on every
	// submittable form page. The confirmation page has no form to render and
	// omits it, so the marker coming back means the submission was refused
	// and the form was served again. Checked against both live pages
	// 2026-08-26; FB_PUBLIC_LOAD_DATA_ is on both and cannot serve here.
	formPageMarker = `name="fbzx"`

	// Verified entry map (labels renamed to *_message since; ids unchanged):
	feedbackEntryType       = "entry.1133724148" // MC router: feature_request | contact | feedback
	feedbackEntryRequest    = "entry.3283914"    // paragraph, required, feature_request branch
	feedbackEntryEmail      = "entry.362630686"  // short answer, required, contact branch
	feedbackEntryContactMsg = "entry.744117456"  // paragraph, required, contact branch
	feedbackEntrySection    = "entry.428594598"  // short answer, optional
	feedbackEntryLayout     = "entry.1419811498" // short answer, optional
	feedbackEntryTheme      = "entry.645449802"  // short answer, optional
	feedbackEntrySource     = "entry.91425066"   // short answer, optional → "hnterminal-web"
)

// feedbackFormAction is a var (like algoliaBase) so tests can point it at a
// stub server.
var feedbackFormAction = "https://docs.google.com/forms/d/e/1FAIpQLSeF3-rJuzrfSDxUhcHGb7xjQlziIecJggqQFILzrpKsUy4xVg/formResponse"

type feedbackRequest struct {
	Message string `json:"message"`
	Section string `json:"section,omitempty"`
	Layout  string `json:"layout,omitempty"`
	Theme   string `json:"theme,omitempty"`
}

func feedbackHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		req.Body = http.MaxBytesReader(w, req.Body, 8<<10)
		var f feedbackRequest
		if err := json.NewDecoder(req.Body).Decode(&f); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_input", "request was invalid")
			return
		}
		f.Message = strings.TrimSpace(f.Message)
		if f.Message == "" || len(f.Message) > feedbackMaxMessage {
			writeError(w, http.StatusBadRequest, "invalid_input", "message is required (2000 chars max)")
			return
		}
		// Free-context fields are capped short so a hostile payload can't
		// bloat the owner's response spreadsheet.
		f.Section = clampStr(f.Section, 16)
		f.Layout = clampStr(f.Layout, 32)
		f.Theme = clampStr(f.Theme, 32)

		form := url.Values{}
		form.Set(feedbackEntryType, "feature_request")
		form.Set(feedbackEntryRequest, f.Message)
		form.Set(feedbackEntrySource, "hnterminal-web")
		if f.Section != "" {
			form.Set(feedbackEntrySection, f.Section)
		}
		if f.Layout != "" {
			form.Set(feedbackEntryLayout, f.Layout)
		}
		if f.Theme != "" {
			form.Set(feedbackEntryTheme, f.Theme)
		}

		if !relayFeedbackForm(w, req, form) {
			return
		}

		trackFeedback(f.Section, f.Layout, f.Theme)
		w.WriteHeader(http.StatusNoContent)
	}
}

// relayFeedbackForm posts the entry values to the Google Form. On failure it
// writes the error response and returns false.
func relayFeedbackForm(w http.ResponseWriter, req *http.Request, form url.Values) bool {
	if err := postFeedbackForm(req.Context(), form); err != nil {
		writeError(w, http.StatusBadGateway, "upstream_unavailable", "feedback could not be delivered; try again later")
		return false
	}
	return true
}

// postFeedbackForm posts the entry values to the Google Form and reports the
// outcome without touching the response, so callers can treat the relay as
// best-effort (waitlist) or fatal (feedback). Failures are logged here.
func postFeedbackForm(ctx context.Context, form url.Values) error {
	want, err := url.Parse(feedbackFormAction)
	if err != nil {
		log.Printf("feedback: parse form action: %v", err)
		return err
	}
	upReq, err := http.NewRequestWithContext(ctx, http.MethodPost, feedbackFormAction, strings.NewReader(form.Encode()))
	if err != nil {
		log.Printf("feedback: build upstream request: %v", err)
		return err
	}
	upReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	upReq.Header.Set("User-Agent", "HNTerminal/1.0 (+feedback relay)")

	resp, err := httpClient.Do(upReq)
	if err != nil {
		log.Printf("feedback: upstream: %v", err)
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 32<<10))
		log.Printf("feedback: upstream status %d", resp.StatusCode)
		return fmt.Errorf("feedback upstream status %d", resp.StatusCode)
	}
	// A 2xx alone is not proof the response was recorded. A form restricted
	// to signed-in users redirects to the account host, which the client
	// follows to another 200, and a refused submission comes back as the
	// form page under a 200. Both are caught below. A form closed to
	// responses still reads as success: that page carries no form either,
	// and no marker separating it from the confirmation was verifiable
	// without closing the live form.
	if want.Host != resp.Request.URL.Host {
		log.Printf("feedback: upstream redirected to %s", resp.Request.URL.Host)
		return fmt.Errorf("feedback upstream redirected to %s", resp.Request.URL.Host)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		log.Printf("feedback: read upstream body: %v", err)
		return err
	}
	if bytes.Contains(body, []byte(formPageMarker)) {
		log.Printf("feedback: upstream re-served the form page; response not recorded")
		return errors.New("feedback upstream did not record the response")
	}
	return nil
}

func clampStr(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) > max {
		return s[:max]
	}
	return s
}

func trackFeedback(section, layout, theme string) {
	captureEvent(phEvent{
		Event:      "feature_request",
		DistinctID: "backend",
		Properties: map[string]any{
			"section": section,
			"layout":  layout,
			"theme":   theme,
		},
	})
}
