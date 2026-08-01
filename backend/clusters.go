package main

import (
	"net/url"
	"sort"
	"strings"
)

// clusterStories groups submissions in the current poll corpus. Exact canonical
// URL matches are duplicates; otherwise, titles need three shared meaningful
// terms and a high Jaccard score. This bounded local pass avoids issuing an
// Algolia request for every story on every poll.
func clusterStories(stories []Story) map[int]int {
	parent := make([]int, len(stories))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	join := func(a, b int) {
		a, b = find(a), find(b)
		if a != b {
			parent[b] = a
		}
	}
	for i := range stories {
		for j := 0; j < i; j++ {
			if storiesRelated(stories[i], stories[j]) {
				join(i, j)
			}
		}
	}
	members := make(map[int][]int)
	for i := range stories {
		members[find(i)] = append(members[find(i)], stories[i].ID)
	}
	result := make(map[int]int)
	for _, ids := range members {
		if len(ids) < 2 {
			continue
		}
		for _, id := range ids {
			result[id] = len(ids)
		}
	}
	return result
}

func storiesRelated(a, b Story) bool {
	au, bu := canonicalStoryURL(a.URL), canonicalStoryURL(b.URL)
	if au != "" && au == bu {
		return true
	}
	aTerms, bTerms := titleTerms(a.Title), titleTerms(b.Title)
	if len(aTerms) < 3 || len(bTerms) < 3 {
		return false
	}
	shared := 0
	for term := range aTerms {
		if bTerms[term] {
			shared++
		}
	}
	union := len(aTerms) + len(bTerms) - shared
	return shared >= 3 && float64(shared)/float64(union) >= 0.70
}

func canonicalStoryURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	u.Scheme = ""
	u.Host = strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	u.Fragment = ""
	q := u.Query()
	for key := range q {
		if strings.HasPrefix(strings.ToLower(key), "utm_") {
			q.Del(key)
		}
	}
	u.RawQuery = q.Encode()
	u.Path = strings.TrimSuffix(u.Path, "/")
	return u.String()
}

var titleStopWords = map[string]bool{"a": true, "an": true, "and": true, "for": true, "from": true, "how": true, "in": true, "of": true, "on": true, "the": true, "to": true, "with": true}

func titleTerms(title string) map[string]bool {
	terms := make(map[string]bool)
	for _, word := range strings.FieldsFunc(strings.ToLower(title), func(r rune) bool { return r < 'a' || r > 'z' }) {
		if len(word) >= 3 && !titleStopWords[word] {
			terms[word] = true
		}
	}
	return terms
}

func sortedClusterIDs(stories []Story, sizes map[int]int) []int {
	ids := make([]int, 0, len(sizes))
	for _, s := range stories {
		if sizes[s.ID] > 1 {
			ids = append(ids, s.ID)
		}
	}
	sort.Ints(ids)
	return ids
}
