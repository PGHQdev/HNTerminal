//go:build embedmodel

// These tests need the real MiniLM assets on disk, so they sit behind the
// embedmodel build tag and stay out of the default CI run:
//
//	scripts/fetch-embed-model.sh
//	go test -tags embedmodel ./...
package main

import (
	"reflect"
	"testing"
)

func modelEmbedder(t *testing.T) Embedder {
	t.Helper()
	emb := initStoryEmbedder()
	if emb == nil {
		t.Skip("embed model assets unavailable; run scripts/fetch-embed-model.sh")
	}
	return emb
}

func TestModelEmbeddingMatchesPrototypeShape(t *testing.T) {
	vec, err := modelEmbedder(t).Embed("a story about databases")
	if err != nil {
		t.Fatal(err)
	}
	if len(vec) != 384 {
		t.Fatalf("embedding dims = %d, want 384", len(vec))
	}
	if len(tagPrototypes) != 9 {
		t.Fatalf("prototypes = %d, want 9 topical tags", len(tagPrototypes))
	}
	for tag, proto := range tagPrototypes {
		if len(proto) != len(vec) {
			t.Fatalf("prototype %s dims = %d, want %d", tag, len(proto), len(vec))
		}
	}
}

// Every title here is deliberately free of domain and keyword signal, so the
// expected tags can only come from the shipped prototypes. If regenerating the
// prototypes or retuning semanticThreshold breaks this, semantic tagging has
// materially changed and the numbers deserve another look.
func TestModelSemanticTagsOnUnkeyedTitles(t *testing.T) {
	emb := modelEmbedder(t)
	cases := []struct {
		title string
		want  []string
	}{
		{"Ransomware group leaks hospital records", []string{"security"}},
		{"Maintaining a popular MIT-licensed library alone", []string{"open-source"}},
		{"Supreme Court hears the antitrust case", []string{"policy"}},
		{"The best sourdough starter I have made", nil},
		{"Show HN: I built a raised bed garden watering timer", nil},
	}
	for _, tc := range cases {
		got := semanticTags(tc.title, "", emb, tagPrototypes)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("semanticTags(%q) = %v, want %v", tc.title, got, tc.want)
		}
	}
}

func TestModelClassifyStoryUsesSemanticPass(t *testing.T) {
	emb := modelEmbedder(t)
	got := classifyStory("Ransomware group leaks hospital records", "", "https://example.com/x", emb)
	if !reflect.DeepEqual(got, []string{"security"}) {
		t.Fatalf("classifyStory = %v, want [security]", got)
	}
	got = classifyStory("The best sourdough starter I have made", "", "https://example.com/y", emb)
	if !reflect.DeepEqual(got, []string{"other"}) {
		t.Fatalf("classifyStory = %v, want [other]", got)
	}
}
