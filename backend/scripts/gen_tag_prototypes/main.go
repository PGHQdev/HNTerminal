// Command gen_tag_prototypes embeds one short English blurb per topical tag
// with the production MiniLM model and writes the resulting 384-d vectors to
// tag_prototypes.json. Prototypes are generated offline so a deploy never has
// to reproduce them, and so they always come from the same model the runtime
// Embed call uses.
//
// Usage (from the backend directory, after scripts/fetch-embed-model.sh):
//
//	go run ./scripts/gen_tag_prototypes
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	sentex "github.com/edgetools/go-sentex"
)

// prototypeBlurbs is the source of truth for the prototype text. Keep it in
// sync with assets/embeddings/README.md, and regenerate the JSON whenever a
// blurb changes: a stale table silently mis-tags stories.
// Blurbs read like the stories they should match rather than like glossary
// entries: MiniLM is a sentence-similarity model, and headline-shaped
// prototypes separated the labelled sample far better than keyword lists did.
var prototypeBlurbs = []struct{ tag, blurb string }{
	{"machine-learning", "A new neural network architecture achieves state-of-the-art results on image classification, and researchers release a pretrained model and dataset for the community."},
	{"llm", "Large language models keep getting better: GPT-4 and Claude can now use tools, write code, and answer complex questions with retrieval augmented generation."},
	{"javascript", "JavaScript and TypeScript: a new framework ships, the runtime adds a feature, and the bundler compiles the project faster than ever before."},
	{"python", "Python: the language adds a new feature, a popular library releases a major version, and pip resolves dependencies in a fresh project."},
	{"rust", "Rust: the borrow checker catches a memory bug at compile time, cargo builds the project, and the ecosystem grows with new crates."},
	{"golang", "Go: the compiler produces a fast binary, goroutines handle concurrent requests, and the standard library keeps the toolchain simple."},
	{"compilers", "Compiler and programming language design: a new JIT compiles the hot path, the type system catches errors at compile time, and the language server provides editor completions."},
	{"devops", "Devops and infrastructure: deploying a containerised application on Kubernetes with CI/CD pipelines, monitoring with Prometheus, and orchestrating microservices in the cloud."},
	{"startups", "Startups and venture capital: a Y Combinator company raises a seed round, launches its product, and grows revenue month over month."},
	{"business", "Business and big tech: a company reports quarterly earnings, announces an acquisition, and faces regulatory scrutiny over market power."},
	{"databases", "Database engineering: the SQL query planner picks a better index, and the storage engine handles concurrent transactions at scale."},
	{"hardware", "Computer hardware: a new processor and GPU are built on a smaller semiconductor process for laptops, servers, and embedded boards."},
	{"security", "Computer security: attackers exploit a vulnerability, leak private data, and defenders patch the bug and improve encryption and authentication."},
	{"open-source", "Open source: a maintainer releases a new version of a free software project under a permissive licence on a public repository."},
	{"policy", "Public policy: the government passes a new law, regulators open an antitrust case, and the court rules on data protection and copyright."},
	{"science", "Scientific research: physicists, biologists, and astronomers publish a study with new measurements and experimental results in their field."},
}

func main() {
	modelRoot := flag.String("model", envOr("HNTERMINAL_EMBED_MODEL", "assets/embeddings/hf"), "HuggingFace-style cache root holding the MiniLM assets")
	out := flag.String("out", "assets/embeddings/tag_prototypes.json", "path to write the prototype table to")
	flag.Parse()

	if err := run(*modelRoot, *out); err != nil {
		fmt.Fprintln(os.Stderr, "gen_tag_prototypes:", err)
		os.Exit(1)
	}
}

func run(modelRoot, out string) error {
	dir := filepath.Join(modelRoot, "hub", "models--sentence-transformers--all-MiniLM-L6-v2")
	for _, name := range []string{"model.onnx", "tokenizer.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			return fmt.Errorf("missing %s: %w (run scripts/fetch-embed-model.sh first)", name, err)
		}
	}
	if err := os.Setenv("HF_HOME", modelRoot); err != nil {
		return err
	}
	model, err := sentex.LoadModel()
	if err != nil {
		return fmt.Errorf("load model: %w", err)
	}

	texts := make([]string, len(prototypeBlurbs))
	for i, p := range prototypeBlurbs {
		texts[i] = p.blurb
	}
	vecs, err := model.EmbedBatch(texts)
	if err != nil {
		return fmt.Errorf("embed blurbs: %w", err)
	}

	var b strings.Builder
	b.WriteString("{\n")
	for i, p := range prototypeBlurbs {
		vec, err := json.Marshal(vecs[i])
		if err != nil {
			return err
		}
		comma := ","
		if i == len(prototypeBlurbs)-1 {
			comma = ""
		}
		fmt.Fprintf(&b, "  %q: %s%s\n", p.tag, vec, comma)
	}
	b.WriteString("}\n")

	if err := os.WriteFile(out, []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %d prototypes (%d dims) to %s\n", len(prototypeBlurbs), model.Dimensions(), out)
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
