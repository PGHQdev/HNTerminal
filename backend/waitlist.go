package main

// Waitlist signups are durable in SQLite (waitlist_signups, email-deduped);
// the Google Form relay from feedback.go is kept as a best-effort secondary
// so the owner's spreadsheet keeps filling, but a Form outage can no longer
// lose a signup or fail the request. A signup the Form refused is retried on
// the next submit of that email, so an outage doesn't drop it permanently.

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

// waitlistInterests is the vocabulary a signup may ask for: the classifier's
// topics from tags.go, plus the HN native types, which carry no keyword
// rules. Anything else is dropped. The relay writes these values into the
// owner's response spreadsheet, where a cell that opens with "=" or "+" is
// read as a formula, so an unbounded field would be an injection route.
var waitlistInterests = func() map[string]bool {
	set := map[string]bool{"ask-hn": true, "show-hn": true, "jobs": true}
	for _, r := range tagRules {
		set[r.tag] = true
	}
	return set
}()

// waitlistMessage renders the stored comma-joined interests into the Form's
// contact_message field.
func waitlistMessage(interests string) string {
	msg := "waitlist: hackernews alerts"
	if interests != "" {
		msg += " | interests: " + strings.ReplaceAll(interests, ",", ", ")
	}
	return msg
}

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
		seen := make(map[string]bool, len(f.Interests))
		for _, s := range f.Interests {
			s = strings.ToLower(strings.TrimSpace(s))
			if !waitlistInterests[s] || seen[s] {
				continue
			}
			seen[s] = true
			interests = append(interests, s)
		}
		joined := strings.Join(interests, ",")

		res, err := db.Exec(`INSERT INTO waitlist_signups (email, interests, created_at)
			VALUES (?, ?, strftime('%s','now'))
			ON CONFLICT(email) DO NOTHING`, f.Email, joined)
		if err != nil {
			log.Printf("waitlist: store signup: %v", err)
			writeError(w, http.StatusInternalServerError, "internal", "could not save signup; try again later")
			return
		}
		// Duplicates answer 204 too: idempotent for the user, and the response
		// doesn't reveal whether an email was already on the list.
		inserted, _ := res.RowsAffected()

		// Relay whenever the Form has not taken this signup yet: a fresh row,
		// or an existing row whose earlier relay failed. Without the second
		// case an outage would lose the signup for good, because every later
		// submit of that email stops at ON CONFLICT DO NOTHING.
		relay, relayInterests := inserted > 0, joined
		if !relay {
			var stored string
			var done int
			err := db.QueryRow(`SELECT interests, relayed FROM waitlist_signups WHERE email = ?`,
				f.Email).Scan(&stored, &done)
			switch {
			case err != nil:
				log.Printf("waitlist: read relay state: %v", err)
			case done == 0:
				// The stored row stays authoritative, so the retry carries the
				// original picks and the spreadsheet matches the database.
				relay, relayInterests = true, stored
			}
		}

		relayed := false
		if relay {
			form := url.Values{}
			form.Set(feedbackEntryType, "contact")
			form.Set(feedbackEntryEmail, f.Email)
			form.Set(feedbackEntryContactMsg, waitlistMessage(relayInterests))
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
