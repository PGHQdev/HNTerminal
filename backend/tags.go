package main

import (
	"sort"
	"strings"
)

// tagRules is deliberately small and explicit. It makes tag assignment
// predictable and free; a model is only warranted after real tag misses show
// that this vocabulary is insufficient.
var tagRules = []struct {
	tag      string
	keywords []string
}{
	{"ai", []string{"artificial intelligence", "machine learning", "large language model", "generative ai", "chatgpt", "claude", " llm"}},
	{"business", []string{"startup", "funding", "acquisition", "venture capital", "earnings"}},
	{"databases", []string{"database", "postgres", "postgresql", "sqlite", "mysql", " sql"}},
	{"hardware", []string{"hardware", " cpu", " gpu", "chip", "semiconductor", "embedded"}},
	{"open-source", []string{"open source", "open-source", "github", "gitlab"}},
	{"policy", []string{"government", "regulation", "legislation", "election", "antitrust"}},
	{"programming", []string{"programming", "compiler", "javascript", "typescript", "python", "golang", "rust", "c++"}},
	{"science", []string{"science", "physics", "biology", "mathematics", "climate", "space"}},
	{"security", []string{"security", "vulnerability", "cve-", "exploit", "malware", "encryption", "privacy"}},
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
