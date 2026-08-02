package main

import (
	"encoding/json"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	// MiniLM scores a short headline against a topic prototype far lower than
	// it scores two paraphrases of the same sentence, so the 0.40 the design
	// started from never fired on real titles. 0.30 was measured against a
	// labelled headline sample: it keeps every off-topic title untagged while
	// still catching the stories domain and keyword passes miss.
	semanticThreshold     = 0.30
	semanticTagCap        = 2
	semanticTextLimit     = 500
	defaultPrototypesPath = "assets/embeddings/tag_prototypes.json"
)

// Embedder produces a sentence embedding for semantic tag scoring.
type Embedder interface {
	Embed(text string) ([]float32, error)
}

// storyEmbedder stays nil when the MiniLM assets are missing, which turns the
// semantic pass into a no-op instead of taking the poller down.
var storyEmbedder Embedder

var (
	tagPrototypes     map[string][]float32
	prototypesLogOnce sync.Once
)

func init() {
	loadDefaultTagPrototypes()
}

func loadDefaultTagPrototypes() {
	path := os.Getenv("HNTERMINAL_TAG_PROTOTYPES")
	if path == "" {
		path = defaultPrototypesPath
	}
	protos, err := loadTagPrototypes(path)
	if err != nil {
		if os.IsNotExist(err) {
			prototypesLogOnce.Do(func() {
				log.Printf("tag prototypes not found at %s; semantic tagging disabled", path)
			})
			return
		}
		prototypesLogOnce.Do(func() {
			log.Printf("load tag prototypes from %s: %v; semantic tagging disabled", path, err)
		})
		return
	}
	tagPrototypes = protos
}

func classifyInput(title, text string) string {
	input := title
	if text != "" {
		if input != "" {
			input += "\n"
		}
		input += text
	}
	if len(input) > semanticTextLimit {
		input = input[:semanticTextLimit]
	}
	return input
}

func cosine(a, b []float32) float64 {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		av := float64(a[i])
		bv := float64(b[i])
		dot += av * bv
		normA += av * av
		normB += bv * bv
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func semanticTags(title, text string, emb Embedder, prototypes map[string][]float32) []string {
	if emb == nil || len(prototypes) == 0 {
		return nil
	}
	input := classifyInput(title, text)
	vec, err := emb.Embed(input)
	if err != nil {
		log.Printf("topic classifier: embed failed: %v", err)
		return nil
	}
	if len(vec) == 0 {
		return nil
	}

	type scored struct {
		tag   string
		score float64
	}
	var matches []scored
	for tag, proto := range prototypes {
		if tag == "other" {
			continue
		}
		if score := cosine(vec, proto); score >= semanticThreshold {
			matches = append(matches, scored{tag: tag, score: score})
		}
	}
	if len(matches) == 0 {
		return nil
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].tag < matches[j].tag
	})
	if len(matches) > semanticTagCap {
		matches = matches[:semanticTagCap]
	}
	tags := make([]string, len(matches))
	for i, m := range matches {
		tags[i] = m.tag
	}
	sort.Strings(tags)
	return tags
}

func loadTagPrototypes(path string) (map[string][]float32, error) {
	path = filepath.Clean(path)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw map[string][]float32
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	out := make(map[string][]float32, len(raw))
	for tag, vec := range raw {
		tag = strings.TrimSpace(tag)
		if tag == "" || len(vec) == 0 {
			continue
		}
		out[tag] = vec
	}
	return out, nil
}
