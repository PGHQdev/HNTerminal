package main

// Embedder produces a sentence embedding for semantic tag scoring.
type Embedder interface {
	Embed(text string) ([]float32, error)
}

// storyEmbedder is nil until ONNX model init succeeds (task 2).
var storyEmbedder Embedder

func semanticTags(title, text string, emb Embedder) []string {
	if emb == nil {
		return nil
	}
	return nil
}
