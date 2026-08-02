package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type stubEmbedder struct {
	vecs map[string][]float32
	fn   func(string) ([]float32, error)
}

func (s stubEmbedder) Embed(text string) ([]float32, error) {
	if s.fn != nil {
		return s.fn(text)
	}
	if v, ok := s.vecs[text]; ok {
		return v, nil
	}
	return make([]float32, 3), nil
}

func TestCosineIdentical(t *testing.T) {
	v := []float32{1, 2, 3}
	if got := cosine(v, v); got < 0.999 || got > 1.001 {
		t.Fatalf("cosine identical = %v, want 1", got)
	}
}

func TestClassifyInputJoinsAndTruncates(t *testing.T) {
	got := classifyInput("title", "body")
	if got != "title\nbody" {
		t.Fatalf("got %q", got)
	}
	long := make([]byte, semanticTextLimit+50)
	for i := range long {
		long[i] = 'x'
	}
	got = classifyInput("t", string(long))
	if len(got) != semanticTextLimit {
		t.Fatalf("len = %d, want %d", len(got), semanticTextLimit)
	}
}

func TestSemanticTagsThresholdAndCap(t *testing.T) {
	proto := map[string][]float32{
		"machine-learning": {1, 0, 0},
		"security":         {0, 1, 0},
		"javascript":       {0, 0, 1},
	}
	emb := stubEmbedder{vecs: map[string][]float32{
		"llm jailbreak tools": {0.9, 0.8, 0},
	}}
	got := semanticTags("llm jailbreak tools", "", emb, proto)
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	if !reflect.DeepEqual(got, []string{"machine-learning", "security"}) {
		t.Fatalf("got %v, want [machine-learning security]", got)
	}
}

func TestSemanticTagsBelowThreshold(t *testing.T) {
	proto := map[string][]float32{
		"machine-learning": {1, 0, 0},
	}
	emb := stubEmbedder{vecs: map[string][]float32{
		"garden update": {0.1, 0.9, 0},
	}}
	got := semanticTags("garden update", "", emb, proto)
	if got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}

func TestSemanticTagsNilEmbedder(t *testing.T) {
	proto := map[string][]float32{"machine-learning": {1, 0, 0}}
	if got := semanticTags("ml news", "", nil, proto); got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}

func TestSemanticTagsSkipsOther(t *testing.T) {
	proto := map[string][]float32{
		"other":             {1, 0, 0},
		"machine-learning": {1, 0, 0},
	}
	emb := stubEmbedder{vecs: map[string][]float32{
		"story": {1, 0, 0},
	}}
	got := semanticTags("story", "", emb, proto)
	if !reflect.DeepEqual(got, []string{"machine-learning"}) {
		t.Fatalf("got %v", got)
	}
}

func TestLoadTagPrototypes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tag_prototypes.json")
	if err := os.WriteFile(path, []byte(`{"machine-learning":[1,0,0],"security":[0,1,0]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := loadTagPrototypes(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]float32{
		"machine-learning": {1, 0, 0},
		"security":         {0, 1, 0},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestClassifyStoryWithSemantic(t *testing.T) {
	savedProtos := tagPrototypes
	defer func() { tagPrototypes = savedProtos }()
	tagPrototypes = map[string][]float32{
		"machine-learning": {1, 0, 0},
		"security":         {0, 1, 0},
	}
	// Must miss domain + keyword shortcuts so the semantic pass runs.
	text := "zzzz unrelated jailbreak tooling"
	emb := stubEmbedder{vecs: map[string][]float32{
		text: {0.9, 0.8, 0},
	}}
	got := classifyStory(text, "", "https://example.com/x", emb)
	want := []string{"machine-learning", "security"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
