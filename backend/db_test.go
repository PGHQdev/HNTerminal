package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := openDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestBackupDatabaseUsesLiveDatabaseWithoutResettingIt(t *testing.T) {
	db := testDB(t)
	if err := recordStory(db, Story{ID: 77, Title: "durable", Type: "story"}, 100); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "backup.db")
	if err := backupDatabase(db, destination); err != nil {
		t.Fatal(err)
	}
	backup, err := openDB(destination)
	if err != nil {
		t.Fatal(err)
	}
	defer backup.Close()
	var title string
	if err := backup.QueryRow(`SELECT title FROM stories WHERE id = 77`).Scan(&title); err != nil {
		t.Fatal(err)
	}
	if title != "durable" {
		t.Fatalf("backup title = %q, want durable", title)
	}
}

func TestScorePercentilesUseLatestSnapshot(t *testing.T) {
	db := testDB(t)
	stories := []Story{{ID: 1, Title: "low", Score: 10}, {ID: 2, Title: "middle", Score: 20}, {ID: 3, Title: "high", Score: 30}}
	if err := recordStories(db, stories, 100); err != nil {
		t.Fatal(err)
	}
	percentiles, err := scorePercentiles(db, stories)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int]int{1: 33, 2: 67, 3: 100} {
		if got := percentiles[id]; got != want {
			t.Errorf("percentile for %d = %d, want %d", id, got, want)
		}
	}
}

func TestStoryVelocity(t *testing.T) {
	db := testDB(t)
	const now int64 = 1_000_000

	// Two snapshots one hour apart: 10 -> 40 points => 30 points/hour.
	s := Story{ID: 1, Title: "x", URL: "https://example.com/a", By: "u", Type: "story", Time: now - 7200, Score: 10, Descendants: 2}
	if err := recordStory(db, s, now-3600); err != nil {
		t.Fatal(err)
	}
	s.Score, s.Descendants = 40, 9
	if err := recordStory(db, s, now); err != nil {
		t.Fatal(err)
	}

	vel, heat, err := storyVelocity(db, 1, s.Time, now)
	if err != nil {
		t.Fatal(err)
	}
	if vel != 30 {
		t.Errorf("velocity = %v, want 30", vel)
	}
	if heat <= 0 {
		t.Errorf("heat = %v, want > 0 for a rising story", heat)
	}
}

func TestVelocityZeroWithoutHistory(t *testing.T) {
	db := testDB(t)
	const now int64 = 1_000_000
	s := Story{ID: 2, Title: "y", Type: "story", Time: now - 3600, Score: 5}
	if err := recordStory(db, s, now); err != nil { // single snapshot
		t.Fatal(err)
	}
	vel, _, err := storyVelocity(db, 2, s.Time, now)
	if err != nil {
		t.Fatal(err)
	}
	if vel != 0 {
		t.Errorf("velocity = %v, want 0 with a single snapshot", vel)
	}
}

func TestRecordStoriesBatch(t *testing.T) {
	db := testDB(t)
	const now int64 = 1_500_000
	stories := []Story{
		{ID: 10, Title: "a", Type: "story", Time: now, Score: 3, Descendants: 1},
		{ID: 11, Title: "b", Type: "story", Time: now, Score: 8, Descendants: 4},
	}
	if err := recordStories(db, stories, now); err != nil {
		t.Fatal(err)
	}

	var storyRows, snapRows int
	if err := db.QueryRow(`SELECT count(*) FROM stories`).Scan(&storyRows); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM score_snapshots`).Scan(&snapRows); err != nil {
		t.Fatal(err)
	}
	if storyRows != 2 || snapRows != 2 {
		t.Errorf("got %d stories / %d snapshots, want 2 / 2", storyRows, snapRows)
	}
}

func TestPruneSnapshots(t *testing.T) {
	db := testDB(t)
	const now int64 = 2_000_000

	// Ancient snapshot (20 days old) should be pruned; a fresh one should survive.
	old := Story{ID: 3, Title: "old", Type: "story", Time: now - 20*86400, Score: 5}
	if err := recordStory(db, old, now-20*86400); err != nil {
		t.Fatal(err)
	}
	fresh := Story{ID: 4, Title: "fresh", Type: "story", Time: now - 3600, Score: 7}
	if err := recordStory(db, fresh, now); err != nil {
		t.Fatal(err)
	}

	pruned, err := pruneSnapshots(db, now)
	if err != nil {
		t.Fatal(err)
	}
	if pruned != 1 {
		t.Errorf("pruned %d snapshots, want 1 (the >14d row)", pruned)
	}

	var remaining int
	if err := db.QueryRow(`SELECT count(*) FROM score_snapshots`).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 1 {
		t.Errorf("remaining snapshots = %d, want 1", remaining)
	}
}
