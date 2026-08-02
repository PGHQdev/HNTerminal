package main

import (
	"log"
	"os"
	"path/filepath"

	sentex "github.com/edgetools/go-sentex"
)

const (
	// defaultEmbedModelRoot is a HuggingFace-style cache root, resolved
	// relative to the working directory when no env override is given.
	defaultEmbedModelRoot = "assets/embeddings/hf"
	// embedModelRepoDir is the layout go-sentex looks under inside that root.
	embedModelRepoDir = "hub/models--sentence-transformers--all-MiniLM-L6-v2"
)

// initStoryEmbedder loads the all-MiniLM-L6-v2 sentence embedder from weights
// already on disk. The files are baked into the image at build time, so a
// missing or unreadable asset means the deploy is misconfigured rather than
// something to repair over the network: we log and return nil, and the
// classifier keeps running on domain rules, keywords, and other.
func initStoryEmbedder() Embedder {
	root := embedModelRoot()
	dir := filepath.Join(root, embedModelRepoDir)
	for _, name := range []string{"model.onnx", "tokenizer.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			log.Printf("embed model asset %s unavailable in %s: %v; semantic tagging disabled", name, dir, err)
			return nil
		}
	}
	// go-sentex resolves its cache through HF_HOME only, so point it at the
	// assets we just verified.
	if err := os.Setenv("HF_HOME", root); err != nil {
		log.Printf("set HF_HOME to %s: %v; semantic tagging disabled", root, err)
		return nil
	}
	model, err := sentex.LoadModel()
	if err != nil {
		log.Printf("load embed model from %s: %v; semantic tagging disabled", dir, err)
		return nil
	}
	log.Printf("embed model loaded from %s (%d dims)", dir, model.Dimensions())
	return model
}

func embedModelRoot() string {
	if root := os.Getenv("HNTERMINAL_EMBED_MODEL"); root != "" {
		return root
	}
	if root := os.Getenv("HF_HOME"); root != "" {
		return root
	}
	return defaultEmbedModelRoot
}
