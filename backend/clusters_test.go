package main

import "testing"

func TestClusterStoriesGroupsCanonicalURLAndNearTitles(t *testing.T) {
	stories := []Story{
		{ID: 1, URL: "https://www.example.com/post/?utm_source=hn", Title: "A launch"},
		{ID: 2, URL: "https://example.com/post", Title: "Different title"},
		{ID: 3, Title: "Building a fast Rust compiler for web assembly"},
		{ID: 4, Title: "Building fast Rust compiler for web assembly"},
		{ID: 5, Title: "Entirely unrelated submission"},
	}
	got := clusterStories(stories)
	for _, id := range []int{1, 2, 3, 4} {
		if got[id] != 2 {
			t.Errorf("cluster size for %d = %d, want 2", id, got[id])
		}
	}
	if got[5] != 0 {
		t.Errorf("unrelated story cluster size = %d, want 0", got[5])
	}
}

func TestRecordPollTickPersistsClusters(t *testing.T) {
	db := testDB(t)
	bySection := make(map[string][]Story)
	for _, section := range sections {
		bySection[section.Key] = []Story{{ID: 1, Title: "One", URL: "https://example.com/x"}, {ID: 2, Title: "Two", URL: "https://example.com/x?utm_source=hn"}}
	}
	if err := recordPollTick(db, bySection, 100); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{1, 2} {
		size, err := storyClusterSize(db, id)
		if err != nil || size != 2 {
			t.Errorf("cluster %d = %d, %v; want 2, nil", id, size, err)
		}
	}
}
