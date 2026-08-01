package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type TopicCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// topicHandler limits counts to the selected section's current story IDs, while
// the counts themselves come from the durable story_tags table.
func topicHandler(db *sql.DB, c *cache, memory *sectionMemory) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		sec, ok := sectionByKey(chi.URLParam(req, "section"))
		if !ok {
			writeError(w, http.StatusNotFound, "not_found", "unknown section")
			return
		}
		payload := c.getSection(req.Context(), sec.Key)
		if payload == nil {
			var err error
			payload, err = buildSection(req.Context(), db, sec, nowUnix())
			if err != nil {
				writeUpstreamError(w, err, "story data is temporarily unavailable")
				return
			}
			c.setSection(req.Context(), sec.Key, payload)
			memory.set(sec.Key, payload)
		}
		var stories []Story
		if err := json.Unmarshal(payload, &stories); err != nil {
			writeError(w, http.StatusInternalServerError, "invalid_payload", "stored section data is invalid")
			return
		}
		topics, err := topicCounts(db, stories)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "topics_unavailable", "topic data is temporarily unavailable")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(topics)
	}
}

func nowUnix() int64 { return timeNow().Unix() }

// timeNow is replaceable in tests without coupling topic aggregation to HTTP.
var timeNow = func() time.Time { return time.Now() }

func topicCounts(db *sql.DB, stories []Story) ([]TopicCount, error) {
	if len(stories) == 0 {
		return []TopicCount{}, nil
	}
	args := make([]any, len(stories))
	marks := make([]string, len(stories))
	for i, story := range stories {
		args[i], marks[i] = story.ID, "?"
	}
	rows, err := db.Query(`SELECT tag, COUNT(*) FROM story_tags WHERE story_id IN (`+strings.Join(marks, ",")+`) GROUP BY tag ORDER BY COUNT(*) DESC, tag`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var topics []TopicCount
	for rows.Next() {
		var topic TopicCount
		if err := rows.Scan(&topic.Tag, &topic.Count); err != nil {
			return nil, err
		}
		topics = append(topics, topic)
	}
	return topics, rows.Err()
}
