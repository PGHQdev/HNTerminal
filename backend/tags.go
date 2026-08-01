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
