package main

import (
	"database/sql"
	"fmt"
	"math"
	"sort"
	"time"

	_ "modernc.org/sqlite"
)

const (
	snapshotRetention = 14 * 24 * time.Hour // prune older; a story is live on HN for days
	velocityWindow    = 2 * time.Hour       // recent window velocity is measured over
)

func openDB(path string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func backupDatabase(db *sql.DB, destination string) error {
	if destination == "" {
		return fmt.Errorf("backup destination is required")
	}
	_, err := db.Exec(`VACUUM INTO ?`, destination)
	return err
}

func migrate(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS stories (
  id            INTEGER PRIMARY KEY,
  title         TEXT,
  url           TEXT,
  domain        TEXT,
  by            TEXT,
  type          TEXT,
  submitted_at  INTEGER,
  first_seen_at INTEGER,
  last_score    INTEGER,
  last_comments INTEGER
);
CREATE TABLE IF NOT EXISTS score_snapshots (
  story_id      INTEGER NOT NULL,
  score         INTEGER NOT NULL,
  comment_count INTEGER NOT NULL,
  captured_at   INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_snapshots_story_time ON score_snapshots(story_id, captured_at);
CREATE TABLE IF NOT EXISTS story_tags (
  story_id INTEGER NOT NULL,
  tag      TEXT NOT NULL,
  PRIMARY KEY (story_id, tag)
);
CREATE INDEX IF NOT EXISTS idx_story_tags_tag ON story_tags(tag);
CREATE TABLE IF NOT EXISTS story_clusters (
  story_id     INTEGER PRIMARY KEY,
  cluster_size INTEGER NOT NULL CHECK (cluster_size > 1)
);
CREATE TABLE IF NOT EXISTS waitlist_signups (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  email      TEXT NOT NULL UNIQUE COLLATE NOCASE,
  interests  TEXT NOT NULL DEFAULT '',
  relayed    INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS schema_migrations (
  version    INTEGER PRIMARY KEY,
  applied_at INTEGER NOT NULL
);
INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (1, strftime('%s','now'));`)
	return err
}

func recordPollTick(db *sql.DB, sectionStories map[string][]Story, now int64) error {
	if len(sectionStories) != len(sections) {
		return fmt.Errorf("poll tick has %d sections, want %d", len(sectionStories), len(sections))
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	seen := make(map[int]struct{})
	all := make([]Story, 0)
	for _, sec := range sections {
		stories, ok := sectionStories[sec.Key]
		if !ok {
			return fmt.Errorf("poll tick missing section %s", sec.Key)
		}
		for _, story := range stories {
			if _, exists := seen[story.ID]; exists {
				continue
			}
			seen[story.ID] = struct{}{}
			all = append(all, story)
			if err := recordStory(tx, story, now); err != nil {
				return err
			}
		}
	}
	if err := replaceStoryClusters(tx, all); err != nil {
		return err
	}
	return tx.Commit()
}

// execer is satisfied by both *sql.DB and *sql.Tx, so recordStory works
// standalone (tests) or inside a batched tick transaction (poller).
type execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

// recordStories writes a whole poll tick in one transaction — batched inserts,
// atomic per tick, one fsync instead of ~2 per story (ADR-0003).
func recordStories(db *sql.DB, stories []Story, now int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, s := range stories {
		if err := recordStory(tx, s, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// recordStory upserts the story row and appends one snapshot at `now`.
func recordStory(db execer, s Story, now int64) error {
	_, err := db.Exec(`
INSERT INTO stories (id, title, url, domain, by, type, submitted_at, first_seen_at, last_score, last_comments)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  title=excluded.title, url=excluded.url, domain=excluded.domain,
  last_score=excluded.last_score, last_comments=excluded.last_comments`,
		s.ID, s.Title, s.URL, hostname(s.URL), s.By, s.Type, s.Time, now, s.Score, s.Descendants)
	if err != nil {
		return err
	}
	_, err = db.Exec(
		`INSERT INTO score_snapshots (story_id, score, comment_count, captured_at) VALUES (?, ?, ?, ?)`,
		s.ID, s.Score, s.Descendants, now)
	if err != nil {
		return err
	}
	return replaceStoryTags(db, s)
}

func replaceStoryTags(db execer, s Story) error {
	if _, err := db.Exec(`DELETE FROM story_tags WHERE story_id = ?`, s.ID); err != nil {
		return err
	}
	for _, tag := range classifyStory(s.Title, s.Text, s.URL, storyEmbedder) {
		if _, err := db.Exec(`INSERT INTO story_tags (story_id, tag) VALUES (?, ?)`, s.ID, tag); err != nil {
			return err
		}
	}
	return nil
}

func replaceStoryClusters(db execer, stories []Story) error {
	if _, err := db.Exec(`DELETE FROM story_clusters`); err != nil {
		return err
	}
	for storyID, size := range clusterStories(stories) {
		if _, err := db.Exec(`INSERT INTO story_clusters (story_id, cluster_size) VALUES (?, ?)`, storyID, size); err != nil {
			return err
		}
	}
	return nil
}

func storyClusterSize(db *sql.DB, storyID int) (int, error) {
	var size int
	err := db.QueryRow(`SELECT cluster_size FROM story_clusters WHERE story_id = ?`, storyID).Scan(&size)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return size, err
}

func storyTags(db *sql.DB, storyID int) ([]string, error) {
	rows, err := db.Query(`SELECT tag FROM story_tags WHERE story_id = ? ORDER BY tag`, storyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tags []string
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

func pruneSnapshots(db *sql.DB, now int64) (int64, error) {
	cutoff := now - int64(snapshotRetention.Seconds())
	res, err := db.Exec(`DELETE FROM score_snapshots WHERE captured_at < ?`, cutoff)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// storyVelocity derives points-per-hour over the recent window plus an
// age-decayed heat, from snapshots. Read-time only — nothing is written back.
// ponytail: one query per story; batch if the corpus ever makes this hot.
// scorePercentiles ranks each supplied story against the latest complete poll
// snapshot. The snapshot is durable history, rather than a transient response
// ordering; ties intentionally share the same "at or below" percentile.
func scorePercentiles(db *sql.DB, stories []Story) (map[int]int, error) {
	rows, err := db.Query(`SELECT score FROM score_snapshots WHERE captured_at = (SELECT MAX(captured_at) FROM score_snapshots)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var scores []int
	for rows.Next() {
		var score int
		if err := rows.Scan(&score); err != nil {
			return nil, err
		}
		scores = append(scores, score)
	}
	if err := rows.Err(); err != nil || len(scores) == 0 {
		return nil, err
	}
	sort.Ints(scores)
	percentiles := make(map[int]int, len(stories))
	for _, story := range stories {
		atOrBelow := sort.Search(len(scores), func(i int) bool { return scores[i] > story.Score })
		percentiles[story.ID] = int(math.Round(float64(atOrBelow) * 100 / float64(len(scores))))
	}
	return percentiles, nil
}

func storyVelocity(db *sql.DB, storyID, submittedAt, now int64) (vel, heat float64, err error) {
	cutoff := now - int64(velocityWindow.Seconds())
	rows, err := db.Query(`SELECT score, captured_at FROM score_snapshots
		WHERE story_id=? AND captured_at>=? ORDER BY captured_at ASC`, storyID, cutoff)
	if err != nil {
		return 0, 0, err
	}
	defer rows.Close()

	var firstScore, firstAt, lastScore, lastAt int64
	n := 0
	for rows.Next() {
		var score, at int64
		if err := rows.Scan(&score, &at); err != nil {
			return 0, 0, err
		}
		if n == 0 {
			firstScore, firstAt = score, at
		}
		lastScore, lastAt = score, at
		n++
	}
	if err := rows.Err(); err != nil {
		return 0, 0, err
	}
	if n < 2 || lastAt == firstAt {
		return 0, 0, nil // not enough history yet
	}

	hours := float64(lastAt-firstAt) / 3600
	vel = float64(lastScore-firstScore) / hours
	ageHours := math.Max(0, float64(now-submittedAt)) / 3600
	heat = vel / math.Sqrt(ageHours+2) // a young fast climber outranks a stale high score
	return vel, heat, nil
}
