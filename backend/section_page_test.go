package main

import (
	"testing"
)

func TestMaxDepthConstants(t *testing.T) {
	if pageSize != 100 || maxPages != 5 || maxDepth != 500 {
		t.Fatalf("pageSize=%d maxPages=%d maxDepth=%d", pageSize, maxPages, maxDepth)
	}
	if maxDepth != pageSize*maxPages {
		t.Fatalf("maxDepth=%d != pageSize*maxPages=%d", maxDepth, pageSize*maxPages)
	}
}

func TestPaginateStoriesPage0(t *testing.T) {
	all := make([]Story, 250)
	for i := range all {
		all[i] = Story{ID: i + 1, Title: "x"}
	}
	got, err := paginateStories(all, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.Page != 0 || got.PageSize != 100 || got.Total != 250 || got.TotalPages != 3 || !got.HasMore {
		t.Fatalf("meta = %+v", got)
	}
	if len(got.Stories) != 100 || got.Stories[0].ID != 1 || got.Stories[99].ID != 100 {
		t.Fatalf("stories slice wrong: len=%d first=%d last=%d", len(got.Stories), got.Stories[0].ID, got.Stories[99].ID)
	}
}

func TestPaginateStoriesRejectsPastMaxPages(t *testing.T) {
	if _, err := paginateStories(nil, 5); err == nil {
		t.Fatal("want error for page >= maxPages")
	}
}

func TestPaginateStoriesShortListEmptyPage(t *testing.T) {
	all := []Story{{ID: 1}}
	got, err := paginateStories(all, 1) // page 1 is allowed (<5) but empty
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Stories) != 0 || got.HasMore || got.Total != 1 || got.TotalPages != 1 {
		t.Fatalf("got %+v", got)
	}
}
