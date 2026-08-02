package main

import (
	"sort"
	"strings"
)

// tagRules is deliberately small and explicit. It makes tag assignment
// predictable and free; a model is only warranted after real tag misses show
// that this vocabulary is insufficient.
//
// Tags are ordered so earlier rules don't shadow later ones — a story can
// match multiple tags.
var tagRules = []struct {
	tag      string
	keywords []string
}{
	// AI — split into ML research and LLM/GPT-specific
	{"machine-learning", []string{"machine learning", "neural network", "deep learning", "reinforcement learning", "transformer model", "computer vision", "natural language processing", "gradient descent", "backpropagation", "dataset", "embedding", "stable diffusion", "diffusion model", "gan", "generative adversarial", "rlhf"}},
	{"llm", []string{"large language model", "large language models", "llm", "generative ai", "chatgpt", "gpt-4", "gpt4", "claude", "gemini", "copilot", "prompt engineering", "rag", "retrieval augmented", "fine-tuning", "openai", "anthropic", "mistral", "llama"}},

	// Programming languages — split out from the old broad "programming" bucket
	{"javascript", []string{"javascript", "typescript", "node.js", "nodejs", "deno", "bun", "react", "vue", "svelte", "angular", "npm", "yarn", "webpack", "vite", "esbuild", "ecmascript", "tc39"}},
	{"python", []string{"python", "django", "flask", "fastapi", "pypi", "pip", "cpython", "pandas", "numpy", "jupyter", "asyncio"}},
	{"rust", []string{"rust", "cargo", "rustc", "rust-lang", "wasm", "webassembly"}},
	{"golang", []string{"golang", "go programming", "go language", " go ", "\"go\""}},
	{"compilers", []string{"compiler", "interpreter", "programming language design", "language server", "lsp", "llvm", "parser", "type system", "formal verification", "static analysis", "jit", "just-in-time"}},

	// Infrastructure & devops
	{"devops", []string{"kubernetes", "k8s", "docker", "terraform", "ansible", "ci/cd", "continuous integration", "continuous deployment", "github actions", "jenkins", "cloud", "aws", "gcp", "azure", "serverless", "microservice", "grpc", "prometheus", "observability"}},

	// Startups vs broader business
	{"startups", []string{"startup", "venture capital", "venture funding", "seed round", "series a", "series b", "y combinator", "yc ", "accelerator", "pivot", "bootstrapped"}},
	{"business", []string{"business", "acquisition", "earnings", "revenue", "profit", "market cap", "valuation", "ipo", "quarterly", "layoff", "hiring freeze"}},

	// Keep existing focused categories
	{"databases", []string{"database", "postgres", "postgresql", "sqlite", "mysql", "sql", "nosql", "redis", "duckdb", "clickhouse"}},
	{"hardware", []string{"hardware", "cpu", "gpu", "chip", "semiconductor", "embedded", "fpga", "risc-v", "arm", "processor", "microcontroller", "soc"}},
	{"security", []string{"security", "vulnerability", "cve-", "exploit", "malware", "encryption", "privacy", "zero-day", "ransomware", "supply chain attack", "authentication", "authorization", "hacking"}},
	{"open-source", []string{"open source", "open-source", "github", "gitlab", "mit license", "gpl", "apache license", "source available"}},
	{"policy", []string{"government", "regulation", "legislation", "election", "antitrust", "copyright", "section 230", "data protection", "gdpr", "net neutrality", "supreme court", "congress"}},

	// Science
	{"science", []string{"science", "physics", "biology", "mathematics", "climate", "space", "nasa", "research paper", "study finds", "scientists", "chemistry", "astronomy"}},
}

// inferTags classifies the HN title and body with a controlled taxonomy. Tags
// are sorted so database writes and API responses remain deterministic.
func inferTags(title, text string) []string {
	haystack := strings.ToLower(title + "\n" + text)
	var tags []string
	for _, rule := range tagRules {
		for _, keyword := range rule.keywords {
			if strings.Contains(haystack, keyword) {
				tags = append(tags, rule.tag)
				break
			}
		}
	}
	sort.Strings(tags)
	return tags
}

// classifyStory unions domain and keyword tags first. Semantic embedding runs
// only when those cheaper signals found nothing — MiniLM is on-CPU and was
// previously invoked for every story inside the poll write path.
func classifyStory(title, text, url string, emb Embedder) []string {
	seen := make(map[string]struct{})
	var tags []string
	add := func(ts []string) {
		for _, t := range ts {
			if _, ok := seen[t]; ok {
				continue
			}
			seen[t] = struct{}{}
			tags = append(tags, t)
		}
	}
	add(domainTags(hostname(url)))
	add(inferTags(title, text))
	if len(tags) == 0 && emb != nil && len(tagPrototypes) > 0 {
		add(semanticTags(title, text, emb, tagPrototypes))
	}
	if len(tags) == 0 {
		return []string{"other"}
	}
	sort.Strings(tags)
	return tags
}
