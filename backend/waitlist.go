package main

// Waitlist signups are durable in SQLite (waitlist_signups, email-deduped);
// the Google Form relay from feedback.go is kept as a best-effort secondary
// so the owner's spreadsheet keeps filling, but a Form outage can no longer
// lose a signup or fail the request.

import (
	"database/sql"
	"encoding/json"
	"log"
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

func waitlistHandler(db *sql.DB) http.HandlerFunc {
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

		res, err := db.Exec(`INSERT INTO waitlist_signups (email, interests, created_at)
			VALUES (?, ?, strftime('%s','now'))
			ON CONFLICT(email) DO NOTHING`, f.Email, strings.Join(interests, ","))
		if err != nil {
			log.Printf("waitlist: store signup: %v", err)
			writeError(w, http.StatusInternalServerError, "internal", "could not save signup; try again later")
			return
		}
		// Duplicates answer 204 too: idempotent for the user, and the response
		// doesn't reveal whether an email was already on the list.
		inserted, _ := res.RowsAffected()

		relayed := false
		if inserted > 0 {
			msg := "waitlist: hackernews alerts"
			if len(interests) > 0 {
				msg += " | interests: " + strings.Join(interests, ", ")
			}
			form := url.Values{}
			form.Set(feedbackEntryType, "contact")
			form.Set(feedbackEntryEmail, f.Email)
			form.Set(feedbackEntryContactMsg, msg)
			form.Set(feedbackEntrySource, "hnterminal-web")
			if err := postFeedbackForm(req.Context(), form); err == nil {
				relayed = true
				if _, err := db.Exec(`UPDATE waitlist_signups SET relayed = 1 WHERE email = ?`, f.Email); err != nil {
					log.Printf("waitlist: mark relayed: %v", err)
				}
			}
		}

		if inserted > 0 {
			captureEvent(phEvent{
				Event:      "waitlist_join",
				DistinctID: "backend",
				Properties: map[string]any{
					"interest_count": len(interests),
					"interests":      strings.Join(interests, ","),
					"relayed":        relayed,
				},
			})
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
