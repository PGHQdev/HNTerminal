package main

import (
	"context"
	"encoding/json"
	"fmt"
	stdhtml "html"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/sync/singleflight"
)

// algoliaBase serves the one-call nested comment tree Firebase can't. Overridden in tests.
var algoliaBase = "https://hn.algolia.com/api/v1"

const (
	maxCommentNodes         = 4000
	maxCommentDepth         = 80
	maxCommentResponseBytes = 8 << 20
)

var itemFlights singleflight.Group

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

type RelatedStory struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	URL    string `json:"url,omitempty"`
	Points int    `json:"points"`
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
	Controversy float64          `json:"controversy"`
	Activity    []ActivityBucket `json:"activity,omitempty"`
	Related     []RelatedStory   `json:"related,omitempty"`
	Truncated   bool             `json:"truncated,omitempty"`
}

// ActivityBucket summarizes comments created during one UTC hour. It is a
// server-derived signal from the fetched comment tree; the client only renders it.
type ActivityBucket struct {
	Start int64 `json:"start"`
	Count int   `json:"count"`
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

func activityTimeline(comments []*Comment) []ActivityBucket {
	buckets := make(map[int64]int)
	var walk func([]*Comment)
	walk = func(nodes []*Comment) {
		for _, c := range nodes {
			if c.Time > 0 {
				buckets[c.Time/3600*3600]++
			}
			walk(c.Children)
		}
	}
	walk(comments)
	starts := make([]int64, 0, len(buckets))
	for start := range buckets {
		starts = append(starts, start)
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i] < starts[j] })
	out := make([]ActivityBucket, 0, len(starts))
	for _, start := range starts {
		out = append(out, ActivityBucket{Start: start, Count: buckets[start]})
	}
	return out
}

func relatedStories(ctx context.Context, title string, currentID int) ([]RelatedStory, error) {
	var result struct {
		Hits []struct {
			ObjectID string `json:"objectID"`
			Title    string `json:"title"`
			URL      string `json:"url"`
			Points   int    `json:"points"`
		} `json:"hits"`
	}
	words := strings.Fields(title)
	if len(words) > 2 {
		words = words[:2]
	}
	endpoint := fmt.Sprintf("%s/search?query=%s&tags=story&hitsPerPage=8", algoliaBase, url.QueryEscape(strings.Join(words, " ")))
	if err := getJSON(ctx, endpoint, &result, maxAlgoliaJSONBytes); err != nil {
		return nil, err
	}
	related := make([]RelatedStory, 0, 4)
	for _, hit := range result.Hits {
		id, err := strconv.Atoi(hit.ObjectID)
		if err != nil || id == currentID || hit.Title == "" {
			continue
		}
		related = append(related, RelatedStory{ID: id, Title: hit.Title, URL: hit.URL, Points: hit.Points})
		if len(related) == 4 {
			break
		}
	}
	return related, nil
}

func fetchAlgoliaItem(ctx context.Context, id int) (*algoliaItem, error) {
	var it algoliaItem
	if err := getJSON(ctx, fmt.Sprintf("%s/items/%d", algoliaBase, id), &it, maxAlgoliaJSONBytes); err != nil {
		return nil, err
	}
	if it.ID == 0 {
		return nil, &upstreamError{Kind: "not_found", Status: http.StatusNotFound, Err: fmt.Errorf("item %d not found", id)}
	}
	return &it, nil
}

func fetchUser(ctx context.Context, username string) (AuthorStats, error) {
	if username == "" {
		return AuthorStats{}, nil
	}
	var u AuthorStats
	if err := getJSON(ctx, fmt.Sprintf("%s/user/%s.json", baseURL, url.PathEscape(username)), &u, maxItemJSONBytes); err != nil {
		return AuthorStats{}, err
	}
	return u, nil
}

// toComments flattens Algolia's nested items into the reader's comment tree.
// Deleted/dead nodes (no author and no text) are dropped but their children are
// lifted in place, so a thread hanging off a deleted comment stays intact.
func toComments(items []*algoliaItem) []*Comment {
	out, _ := toCommentsBounded(items)
	return out
}

func toCommentsBounded(items []*algoliaItem) ([]*Comment, bool) {
	state := &commentLimitState{}
	out := commentsBounded(items, 1, state)
	return out, state.truncated
}

type commentLimitState struct {
	count     int
	truncated bool
}

func commentsBounded(items []*algoliaItem, depth int, state *commentLimitState) []*Comment {
	out := make([]*Comment, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		if depth > maxCommentDepth || state.count >= maxCommentNodes {
			state.truncated = true
			break
		}
		kids := commentsBounded(it.Children, depth+1, state)
		if it.Author == "" && it.Text == "" {
			out = append(out, kids...)
			continue
		}
		state.count++
		out = append(out, &Comment{ID: it.ID, By: it.Author, Text: sanitizeCommentHTML(it.Text), Time: it.CreatedAtI, Children: kids})
	}
	return out
}

// itemCache is the subset of *cache that itemHandler needs. Letting tests
// inject an in-memory cache without Redis keeps the miss-only rate-limit path
// unit-testable. ADR-0004: cache is never the source of truth, so a nil cache
// or miss is treated the same as "reassemble from upstream".
type itemCache interface {
	getItem(ctx context.Context, id int) []byte
	setItem(ctx context.Context, id int, payload []byte)
}

// itemHandler serves a cached comment tree for free and spends a rate-limit
// token only on a cache miss (ADR-0007). The limiter protects Algolia, not
// Redis: a hit never reaches the token bucket; a miss consumes a token (429
// when the bucket is empty) and then singleflights the upstream fetch as today.
func itemHandler(c itemCache, l *rateLimiter, onReject func()) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		id, err := strconv.Atoi(chi.URLParam(req, "id"))
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "invalid_input", "item id must be a positive integer")
			return
		}
		// Fast path: a cache hit costs no token and no upstream work.
		if b := c.getItem(req.Context(), id); b != nil {
			var detail ItemDetail
			if json.Unmarshal(b, &detail) == nil {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(&detail)
				return
			}
		}
		// Cache miss: protect Algolia before doing any upstream work.
		if l != nil && !l.allow(requestClientKey(req), time.Now()) {
			log.Printf("event=rate_limit_reject")
			if onReject != nil {
				onReject()
			}
			w.Header().Set("Retry-After", "60")
			writeError(w, http.StatusTooManyRequests, "rate_limited", "too many requests; try again later")
			return
		}
		value, err, _ := itemFlights.Do(strconv.Itoa(id), func() (any, error) {
			// Re-check the cache inside the singleflight: a concurrent miss may
			// have just filled it, so serve the fresh value and skip a redundant
			// fetch rather than hitting Algolia twice.
			if b := c.getItem(req.Context(), id); b != nil {
				var detail ItemDetail
				if json.Unmarshal(b, &detail) == nil {
					return detail, nil
				}
			}
			return assembleItem(req.Context(), c, id)
		})
		if err != nil {
			writeUpstreamError(w, err, "story data is temporarily unavailable")
			return
		}
		detail := value.(ItemDetail)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(&detail)
	}
}

func assembleItem(ctx context.Context, c itemCache, id int) (ItemDetail, error) {
	it, err := fetchAlgoliaItem(ctx, id)
	if err != nil {
		return ItemDetail{}, err
	}
	author, err := fetchUser(ctx, it.Author)
	if err != nil {
		log.Printf("user %s: %v", it.Author, err)
	}
	comments, truncated := toCommentsBounded(it.Children)
	count, depth := treeStats(comments)
	related, relatedErr := relatedStories(ctx, it.Title, it.ID)
	if relatedErr != nil {
		log.Printf("related stories %d: %v", it.ID, relatedErr)
	}
	detail := ItemDetail{ID: it.ID, Title: it.Title, URL: it.URL, Points: it.Points, By: it.Author, Author: author, Comments: comments, Controversy: detailControversy(it.Points, count, depth), Activity: activityTimeline(comments), Related: related, Truncated: truncated}
	for {
		count, depth = treeStats(detail.Comments)
		detail.Controversy = detailControversy(it.Points, count, depth)
		detail.Activity = activityTimeline(detail.Comments)
		b, marshalErr := json.Marshal(detail)
		if marshalErr != nil {
			return ItemDetail{}, marshalErr
		}
		if len(b) <= maxCommentResponseBytes {
			c.setItem(ctx, id, b)
			return detail, nil
		}
		var dropped bool
		detail.Comments, dropped = dropLastComment(detail.Comments)
		if !dropped {
			return ItemDetail{}, fmt.Errorf("comment response exceeds %d bytes", maxCommentResponseBytes)
		}
		detail.Truncated = true
	}
}

func dropLastComment(nodes []*Comment) ([]*Comment, bool) {
	if len(nodes) == 0 {
		return nodes, false
	}
	last := nodes[len(nodes)-1]
	if trimmed, ok := dropLastComment(last.Children); ok {
		last.Children = trimmed
		return nodes, true
	}
	return nodes[:len(nodes)-1], true
}

var allowedCommentTags = map[string]bool{"p": true, "a": true, "i": true, "b": true, "pre": true, "code": true, "blockquote": true, "ul": true, "ol": true, "li": true}

func sanitizeCommentHTML(raw string) string {
	root, err := xhtml.ParseFragment(strings.NewReader(raw), &xhtml.Node{Type: xhtml.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return stdhtml.EscapeString(raw)
	}
	var b strings.Builder
	for _, node := range root {
		renderSafeHTML(&b, node)
	}
	return b.String()
}

func renderSafeHTML(b *strings.Builder, node *xhtml.Node) {
	switch node.Type {
	case xhtml.TextNode:
		b.WriteString(stdhtml.EscapeString(node.Data))
	case xhtml.ElementNode:
		tag := strings.ToLower(node.Data)
		if tag == "script" || tag == "style" || tag == "iframe" || tag == "img" || tag == "svg" || tag == "object" {
			return
		}
		if !allowedCommentTags[tag] {
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				renderSafeHTML(b, child)
			}
			return
		}
		b.WriteByte('<')
		b.WriteString(tag)
		if tag == "a" {
			for _, attr := range node.Attr {
				if strings.ToLower(attr.Key) != "href" || !safeCommentURL(attr.Val) {
					continue
				}
				b.WriteString(` href="`)
				b.WriteString(stdhtml.EscapeString(attr.Val))
				b.WriteByte('"')
			}
		}
		b.WriteByte('>')
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			renderSafeHTML(b, child)
		}
		b.WriteString("</")
		b.WriteString(tag)
		b.WriteByte('>')
	}
}

func safeCommentURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return (scheme == "http" || scheme == "https") && u.Host != ""
}
