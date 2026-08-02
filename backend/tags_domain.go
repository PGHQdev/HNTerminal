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
	"openai.com":          {"ai"},
	"anthropic.com":       {"ai"},
	"deepmind.com":        {"ai"},
	"huggingface.co":      {"ai"},
	"nvidia.com":          {"hardware"},
	"intel.com":           {"hardware"},
	"amd.com":             {"hardware"},
	"arm.com":             {"hardware"},
	"postgresql.org":      {"databases"},
	"sqlite.org":          {"databases"},
	"mysql.com":           {"databases"},
	"mongodb.com":         {"databases"},
	"cve.org":             {"security"},
	"nvd.nist.gov":        {"security"},
	"krebsonsecurity.com": {"security"},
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
