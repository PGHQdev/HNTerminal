package main

import (
	"reflect"
	"testing"
)

func TestInferTagsUsesTitleAndText(t *testing.T) {
	got := inferTags("A Rust compiler", "An open-source project for SQLite security")
	want := []string{"databases", "open-source", "programming", "security"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("inferTags() = %v, want %v", got, want)
	}
}

func TestStoryTagsAreReplacedOnEachPoll(t *testing.T) {
	db := testDB(t)
	story := Story{ID: 42, Title: "Rust security", Type: "story"}
	if err := recordStory(db, story, 100); err != nil {
		t.Fatal(err)
	}
	story.Title = "A garden update"
	if err := recordStory(db, story, 200); err != nil {
		t.Fatal(err)
	}

	tags, err := storyTags(db, story.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 0 {
		t.Errorf("tags after replacement = %v, want none", tags)
	}
}
