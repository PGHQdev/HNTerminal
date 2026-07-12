package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// algoliaBase serves the one-call nested comment tree Firebase can't. Overridden in tests.
var algoliaBase = "https://hn.algolia.com/api/v1"

// algoliaItem is Algolia's nested item shape (story or comment).
type algoliaItem struct {
	ID         int            `json:"id"`
	Author     string         `json:"author"`
	Title      string         `json:"title"`
	URL        string         `json:"url"`
	Points     int            `json:"points"`
	Text       string         `json:"text"`
	CreatedAtI int64          `json:"created_at_i"`
	Children   []*algoliaItem `json:"children"`
}

type Comment struct {
	ID       int        `json:"id"`
	By       string     `json:"by"`
	Text     string     `json:"text"`
	Time     int64      `json:"time"`
	Children []*Comment `json:"children"`
}

type AuthorStats struct {
	ID      string `json:"id"`
	Created int64  `json:"created"`
	Karma   int    `json:"karma"`
}

type ItemDetail struct {
	ID       int         `json:"id"`
	Title    string      `json:"title"`
	URL      string      `json:"url,omitempty"`
	Points   int         `json:"points"`
	By       string      `json:"by"`
	Author   AuthorStats `json:"author"`
	Comments []*Comment  `json:"comments"`

	// Controversy here is richer than the grid's: it's the comments-to-points
	// ratio plus the reply-chain-depth nudge, which the grid can't compute
	// because only this endpoint walks the tree ("the server thinks").
	Controversy float64 `json:"controversy"`
}

// treeStats walks the assembled comment tree once for its total node count and
// deepest reply chain — the two figures the detail-view controversy needs.
func treeStats(comments []*Comment) (count, depth int) {
	for _, c := range comments {
		n, d := treeStats(c.Children)
		count += 1 + n
		if d+1 > depth {
			depth = d + 1
		}
	}
	return count, depth
}

// detailControversy is the full controversy signal (PRD §7.2): the
// comments-to-points ratio, nudged up by a long reply chain — a deep
// back-and-forth reads as more contested than a flat pile at the same ratio.
// ponytail: depth only; two-participant back-and-forth detection deferred until
// the depth nudge visibly under-reads real flame wars.
func detailControversy(points, count, depth int) float64 {
	return controversy(points, count) + float64(max(0, depth-6))*0.1
}

func fetchAlgoliaItem(ctx context.Context, id int) (*algoliaItem, error) {
	var it algoliaItem
	if err := getJSON(ctx, fmt.Sprintf("%s/items/%d", algoliaBase, id), &it); err != nil {
		return nil, err
	}
	return &it, nil
}

func fetchUser(ctx context.Context, username string) (AuthorStats, error) {
	if username == "" {
		return AuthorStats{}, nil
	}
	var u AuthorStats
	if err := getJSON(ctx, fmt.Sprintf("%s/user/%s.json", baseURL, username), &u); err != nil {
		return AuthorStats{}, err
	}
	return u, nil
}

// toComments flattens Algolia's nested items into the reader's comment tree.
// Deleted/dead nodes (no author and no text) are dropped but their children are
// lifted in place, so a thread hanging off a deleted comment stays intact.
func toComments(items []*algoliaItem) []*Comment {
	out := make([]*Comment, 0, len(items))
	for _, it := range items {
		kids := toComments(it.Children)
		if it.Author == "" && it.Text == "" {
			out = append(out, kids...)
			continue
		}
		out = append(out, &Comment{ID: it.ID, By: it.Author, Text: it.Text, Time: it.CreatedAtI, Children: kids})
	}
	return out
}

func itemHandler(w http.ResponseWriter, req *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(req, "id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	it, err := fetchAlgoliaItem(req.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	// Author stats are a bonus; a failure here shouldn't sink the whole thread.
	author, err := fetchUser(req.Context(), it.Author)
	if err != nil {
		log.Printf("user %s: %v", it.Author, err)
	}
	comments := toComments(it.Children)
	count, depth := treeStats(comments)
	detail := ItemDetail{
		ID: it.ID, Title: it.Title, URL: it.URL, Points: it.Points,
		By: it.Author, Author: author, Comments: comments,
		Controversy: detailControversy(it.Points, count, depth),
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(detail)
}
