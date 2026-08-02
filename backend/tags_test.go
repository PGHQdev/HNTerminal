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
	if !reflect.DeepEqual(tags, []string{"other"}) {
		t.Errorf("tags after replacement = %v, want [other]", tags)
	}
}

func TestClassifyStorySkipsSemanticWhenCheapTagsHit(t *testing.T) {
	calls := 0
	emb := stubEmbedder{fn: func(string) ([]float32, error) {
		calls++
		return []float32{1, 0, 0}, nil
	}}
	got := classifyStory("Hello world", "", "https://github.com/foo/bar", emb)
	if calls != 0 {
		t.Fatalf("semantic called %d times; want 0 when domain/keywords hit", calls)
	}
	if !reflect.DeepEqual(got, []string{"open-source"}) {
		t.Fatalf("got %v", got)
	}
}

func TestClassifyStoryUsesSemanticWhenCheapTagsMiss(t *testing.T) {
	savedProtos := tagPrototypes
	defer func() { tagPrototypes = savedProtos }()
	tagPrototypes = map[string][]float32{
		"ai": {1, 0, 0},
	}
	text := "zzzz unrelated headline"
	emb := stubEmbedder{vecs: map[string][]float32{
		text: {1, 0, 0},
	}}
	got := classifyStory(text, "", "https://example.com/x", emb)
	if !reflect.DeepEqual(got, []string{"ai"}) {
		t.Fatalf("got %v want [ai]", got)
	}
}

func TestCachingEmbedderHits(t *testing.T) {
	calls := 0
	inner := stubEmbedder{fn: func(string) ([]float32, error) {
		calls++
		return []float32{1, 2, 3}, nil
	}}
	c := NewCachingEmbedder(inner)
	if _, err := c.Embed("same"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Embed("same"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("calls=%d want 1", calls)
	}
}
