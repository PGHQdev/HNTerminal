package main

import (
	"reflect"
	"testing"
)

func TestClassifyStoryOrderAndOther(t *testing.T) {
	got := classifyStory("Hello world", "", "https://github.com/foo/bar", nil)
	if !reflect.DeepEqual(got, []string{"open-source"}) {
		t.Fatalf("got %v", got)
	}
	got = classifyStory("A garden update", "", "https://example.com/x", nil)
	if !reflect.DeepEqual(got, []string{"other"}) {
		t.Fatalf("got %v", got)
	}
}

func TestClassifyStoryKeepsKeywords(t *testing.T) {
	got := classifyStory("A Rust compiler", "An open-source project for SQLite security", "", nil)
	want := []string{"compilers", "databases", "open-source", "rust", "security"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
