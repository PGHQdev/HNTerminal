package main

import (
	"sync"

	"golang.org/x/sync/singleflight"
)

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

var sectionFlights singleflight.Group

type sectionMemory struct {
	mu      sync.RWMutex
	payload map[string][]byte
}

func newSectionMemory() *sectionMemory { return &sectionMemory{payload: make(map[string][]byte)} }

func (m *sectionMemory) get(key string) []byte {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]byte(nil), m.payload[key]...)
}

func (m *sectionMemory) set(key string, payload []byte) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.payload[key] = append([]byte(nil), payload...)
	m.mu.Unlock()
}

func sectionByKey(key string) (Section, bool) {
	for _, s := range sections {
		if s.Key == key {
			return s, true
		}
	}
	return Section{}, false
}
