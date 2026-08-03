package main

// Waitlist relay → the same Google Form as feedback.go, routed down the
// `contact` branch: email lands in email_id, the interest selections are
// folded into contact_message so the owner's spreadsheet stays one row per
// signup with no new form fields.

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

const (
	waitlistMaxEmail     = 254
	waitlistMaxInterests = 24
)

type waitlistRequest struct {
	Email     string   `json:"email"`
	Interests []string `json:"interests,omitempty"`
}

func waitlistHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		req.Body = http.MaxBytesReader(w, req.Body, 8<<10)
		var f waitlistRequest
		if err := json.NewDecoder(req.Body).Decode(&f); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_input", "request was invalid")
			return
		}
		f.Email = strings.TrimSpace(f.Email)
		at := strings.Index(f.Email, "@")
		if at < 1 || at == len(f.Email)-1 || len(f.Email) > waitlistMaxEmail {
			writeError(w, http.StatusBadRequest, "invalid_input", "a valid email is required")
			return
		}
		if len(f.Interests) > waitlistMaxInterests {
			f.Interests = f.Interests[:waitlistMaxInterests]
		}
		interests := make([]string, 0, len(f.Interests))
		for _, s := range f.Interests {
			if s = clampStr(s, 32); s != "" {
				interests = append(interests, s)
			}
		}

		msg := "waitlist: hackernews alerts"
		if len(interests) > 0 {
			msg += " | interests: " + strings.Join(interests, ", ")
		}

		form := url.Values{}
		form.Set(feedbackEntryType, "contact")
		form.Set(feedbackEntryEmail, f.Email)
		form.Set(feedbackEntryContactMsg, msg)
		form.Set(feedbackEntrySource, "hnterminal-web")

		if !relayFeedbackForm(w, req, form) {
			return
		}

		captureEvent(phEvent{
			Event:      "waitlist_join",
			DistinctID: "backend",
			Properties: map[string]any{
				"interest_count": len(interests),
				"interests":      strings.Join(interests, ","),
			},
		})
		w.WriteHeader(http.StatusNoContent)
	}
}
