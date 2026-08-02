package main

import (
	"sort"
	"strings"
)

func normalizeHost(host string) string {
	host = strings.ToLower(host)
	return strings.TrimPrefix(host, "www.")
}

var domainTagMap = map[string][]string{
	"github.com":          {"open-source"},
	"gitlab.com":          {"open-source"},
	"codeberg.org":        {"open-source"},
	"arxiv.org":           {"science"},
	"openai.com":          {"llm", "machine-learning"},
	"anthropic.com":       {"llm"},
	"deepmind.com":        {"machine-learning"},
	"huggingface.co":      {"machine-learning"},
	"nvidia.com":          {"hardware"},
	"intel.com":           {"hardware"},
	"amd.com":             {"hardware"},
	"arm.com":             {"hardware"},
	"postgresql.org":      {"databases"},
	"sqlite.org":          {"databases"},
	"mysql.com":           {"databases"},
	"mongodb.com":         {"databases"},
	"duckdb.org":          {"databases"},
	"clickhouse.com":      {"databases"},
	"cve.org":             {"security"},
	"nvd.nist.gov":        {"security"},
	"krebsonsecurity.com": {"security"},
	"python.org":          {"python"},
	"pypi.org":            {"python"},
	"rust-lang.org":       {"rust"},
	"crates.io":           {"rust"},
	"go.dev":              {"golang"},
	"pkg.go.dev":          {"golang"},
	"kubernetes.io":       {"devops"},
	"docker.com":          {"devops"},
	"terraform.io":        {"devops"},
	"aws.amazon.com":      {"devops"},
	"cloud.google.com":    {"devops"},
	"ycombinator.com":     {"startups"},
	"techcrunch.com":      {"startups", "business"},
}

func domainTags(host string) []string {
	tags, ok := domainTagMap[normalizeHost(host)]
	if !ok {
		return nil
	}
	out := make([]string, len(tags))
	copy(out, tags)
	sort.Strings(out)
	return out
}
