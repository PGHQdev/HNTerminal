package main

import (
	"reflect"
	"testing"
)

func TestTopicCountsAreScopedToSectionStories(t *testing.T) {
	db := testDB(t)
	stories := []Story{
		{ID: 1, Title: "Rust and SQLite security", Type: "story"},
		{ID: 2, Title: "Rust compiler", Type: "story"},
		{ID: 3, Title: "Python science", Type: "story"},
	}
	if err := recordStories(db, stories, 1); err != nil {
		t.Fatal(err)
	}
	got, err := topicCounts(db, stories[:2])
	if err != nil {
		t.Fatal(err)
	}
	want := []TopicCount{
		{Tag: "rust", Count: 2},
		{Tag: "compilers", Count: 1},
		{Tag: "databases", Count: 1},
		{Tag: "security", Count: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("topicCounts() = %#v, want %#v", got, want)
	}
}
