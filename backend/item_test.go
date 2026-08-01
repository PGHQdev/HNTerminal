package main

import (
	"reflect"
	"testing"
)

func TestActivityTimelineBucketsAndSortsCommentTimes(t *testing.T) {
	comments := []*Comment{
		{Time: 7_500, Children: []*Comment{{Time: 7_201}}},
		{Time: 3_601},
		{Time: 0},
	}
	got := activityTimeline(comments)
	want := []ActivityBucket{{Start: 3_600, Count: 1}, {Start: 7_200, Count: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("activityTimeline() = %#v, want %#v", got, want)
	}
}

func TestDetailControversy(t *testing.T) {
	// A shallow tree: 3 nodes, depth 2, no depth nudge (depth <= 6).
	shallow := []*Comment{
		{ID: 1, Children: []*Comment{{ID: 2}, {ID: 3}}},
	}
	if c, d := treeStats(shallow); c != 3 || d != 2 {
		t.Fatalf("treeStats(shallow) = (%d,%d), want (3,2)", c, d)
	}
	// 50 points, 3 comments, no nudge: pure ratio 3/50 = 0.06.
	if got := detailControversy(50, 3, 2); got != 0.06 {
		t.Errorf("shallow controversy = %v, want 0.06", got)
	}
	// Deep chain lifts controversy above the bare ratio. 30 pts, 90 comments
	// (ratio 3.0), depth 9: nudge = (9-6)*0.1 = 0.3, total 3.3.
	if got := detailControversy(30, 90, 9); got != 3.3 {
		t.Errorf("deep controversy = %v, want 3.3 (ratio 3.0 + depth nudge 0.3)", got)
	}
}

func TestToCommentsLiftsDeletedNodes(t *testing.T) {
	// A deleted node (no author/text) with a live child: the node is dropped,
	// its child lifted to take its place so the thread isn't severed.
	tree := []*algoliaItem{
		{ID: 1, Author: "alice", Text: "top", Children: []*algoliaItem{
			{ID: 2, Author: "", Text: "", Children: []*algoliaItem{
				{ID: 3, Author: "carol", Text: "deep reply"},
			}},
			{ID: 4, Author: "bob", Text: "sibling"},
		}},
	}

	got := toComments(tree)
	if len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("root: got %+v, want single node id=1", got)
	}
	kids := got[0].Children
	if len(kids) != 2 {
		t.Fatalf("got %d children, want 2 (lifted 3 + sibling 4)", len(kids))
	}
	if kids[0].ID != 3 || kids[0].By != "carol" {
		t.Errorf("first child = id %d by %q, want 3/carol (lifted from deleted parent)", kids[0].ID, kids[0].By)
	}
	if kids[1].ID != 4 {
		t.Errorf("second child = id %d, want 4", kids[1].ID)
	}
}
