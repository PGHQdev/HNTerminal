package main

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	sentex "github.com/edgetools/go-sentex"
)

const (
	// defaultEmbedModelRoot is a HuggingFace-style cache root, resolved
	// relative to the working directory when no env override is given.
	defaultEmbedModelRoot = "assets/embeddings/hf"
	// embedModelRepoDir is the layout go-sentex looks under inside that root.
	embedModelRepoDir = "hub/models--sentence-transformers--all-MiniLM-L6-v2"
)

// embedAssets carries the expected digests into the binary. The same file is
// what scripts/fetch-embed-model.sh checks against, so the runtime and the
// fetcher can never disagree about which weights are the right ones.
//
//go:embed assets/embeddings/model_checksums.txt
var embedAssets embed.FS

// initStoryEmbedder loads the all-MiniLM-L6-v2 sentence embedder from weights
// already on disk. The files are baked into the image at build time, so a
// missing or damaged asset means the deploy is misconfigured rather than
// something to repair over the network: we log and return nil, and the
// classifier keeps running on domain rules, keywords, and other.
func initStoryEmbedder() Embedder {
	root := embedModelRoot()
	dir := filepath.Join(root, embedModelRepoDir)
	// go-sentex re-downloads any file whose digest does not match its own
	// pinned constants, so checking first is what keeps a corrupt asset from
	// turning into a HuggingFace fetch inside the container.
	if err := verifyEmbedAssets(dir); err != nil {
		log.Printf("embed model assets in %s: %v; semantic tagging disabled", dir, err)
		return nil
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

// verifyEmbedAssets reports whether every file in the embedded checksum
// manifest is present in dir with the expected SHA256. Hashing ~90MB costs a
// fraction of a second once per process, which is the price of never letting
// the embedding library reach for the network.
func verifyEmbedAssets(dir string) error {
	manifest, err := parseEmbedChecksums()
	if err != nil {
		return err
	}
	return verifyChecksums(dir, manifest)
}

func verifyChecksums(dir string, manifest []embedChecksum) error {
	for _, want := range manifest {
		got, err := sha256File(filepath.Join(dir, want.name))
		if err != nil {
			return err
		}
		if got != want.sum {
			return fmt.Errorf("%s has checksum %s, want %s", want.name, got, want.sum)
		}
	}
	return nil
}

type embedChecksum struct{ sum, name string }

// parseEmbedChecksums reads the sha256sum-format manifest compiled into the
// binary.
func parseEmbedChecksums() ([]embedChecksum, error) {
	raw, err := embedAssets.ReadFile("assets/embeddings/model_checksums.txt")
	if err != nil {
		return nil, err
	}
	var out []embedChecksum
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		out = append(out, embedChecksum{sum: fields[0], name: fields[1]})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("checksum manifest is empty")
	}
	return out, nil
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
