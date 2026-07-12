package main

import "testing"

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
