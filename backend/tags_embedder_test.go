package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitStoryEmbedderDegradesWhenAssetsMissing(t *testing.T) {
	t.Setenv("HNTERMINAL_EMBED_MODEL", t.TempDir())
	if emb := initStoryEmbedder(); emb != nil {
		t.Fatalf("initStoryEmbedder = %v, want nil when the model is absent", emb)
	}
}

func TestInitStoryEmbedderDegradesOnPartialAssets(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, embedModelRepoDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "model.onnx"), []byte("not really a model"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HNTERMINAL_EMBED_MODEL", root)
	if emb := initStoryEmbedder(); emb != nil {
		t.Fatalf("initStoryEmbedder = %v, want nil when the tokenizer is absent", emb)
	}
}

func TestEmbedModelRootPrecedence(t *testing.T) {
	t.Setenv("HNTERMINAL_EMBED_MODEL", "")
	t.Setenv("HF_HOME", "")
	if got := embedModelRoot(); got != defaultEmbedModelRoot {
		t.Fatalf("got %q, want %q", got, defaultEmbedModelRoot)
	}
	t.Setenv("HF_HOME", "/hf")
	if got := embedModelRoot(); got != "/hf" {
		t.Fatalf("got %q, want /hf", got)
	}
	t.Setenv("HNTERMINAL_EMBED_MODEL", "/explicit")
	if got := embedModelRoot(); got != "/explicit" {
		t.Fatalf("got %q, want /explicit", got)
	}
}
