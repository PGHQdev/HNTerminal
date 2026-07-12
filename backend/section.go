package main

// Section is a reader section (the domain concept from CONTEXT.md) mapped to its
// Firebase ranked-list endpoint. This table is the single source for that
// mapping, replacing bare list-name strings threaded through the code.
type Section struct {
	Key  string // stable URL/UI key
	List string // Firebase ranked-list endpoint
}

// Labels live client-side (ADR-0001: the backend assembles data, not chrome).
var sections = []Section{
	{"top", "topstories"},
	{"new", "newstories"},
	{"best", "beststories"},
	{"ask", "askstories"},
	{"show", "showstories"},
	{"jobs", "jobstories"},
}

func sectionByKey(key string) (Section, bool) {
	for _, s := range sections {
		if s.Key == key {
			return s, true
		}
	}
	return Section{}, false
}
