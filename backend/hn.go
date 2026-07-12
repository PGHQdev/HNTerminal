package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"
)

// baseURL is the HN Firebase API root. Overridden in tests.
var baseURL = "https://hacker-news.firebaseio.com/v0"

// maxConcurrency bounds the per-request fan-out fetching individual items.
const maxConcurrency = 16

var httpClient = &http.Client{Timeout: 10 * time.Second}

// Story is the subset of an HN item the reader renders. Fields absent on some
// item types (e.g. jobs have no url) are omitted.
type Story struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url,omitempty"`
	Score       int    `json:"score"`
	Descendants int    `json:"descendants"`
	By          string `json:"by"`
	Time        int64  `json:"time"`
	Type        string `json:"type"`

	// Derived at read time from snapshots (not from Firebase), zero until history exists.
	Velocity float64 `json:"velocity"`
	Heat     float64 `json:"heat"`

	// Controversy: comments-to-points ratio, derived synchronously from the two
	// fields above. Needs no history — set on every response.
	Controversy float64 `json:"controversy"`
}

// controversy is the no-model controversy signal (PRD §7.2): the
// comments-to-points ratio. A value above 1 means comments exceed points —
// HN's own flame-war rule of thumb. score is clamped to 1 so a brand-new
// story (0 points) doesn't divide by zero.
func controversy(score, descendants int) float64 {
	if score < 1 {
		score = 1
	}
	return float64(descendants) / float64(score)
}

// hostname extracts the bare host (sans leading www.) for the domain column.
func hostname(rawURL string) string {
	if rawURL == "" {
		return ""
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

func getJSON(ctx context.Context, url string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: status %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}

func fetchIDs(ctx context.Context, list string) ([]int, error) {
	var ids []int
	err := getJSON(ctx, fmt.Sprintf("%s/%s.json", baseURL, list), &ids)
	return ids, err
}

func fetchItem(ctx context.Context, id int) (Story, error) {
	var s Story
	err := getJSON(ctx, fmt.Sprintf("%s/item/%d.json", baseURL, id), &s)
	return s, err
}

// assembleSection fetches a ranked list's first `limit` items with bounded
// concurrent fan-out, preserving list order.
func assembleSection(ctx context.Context, list string, limit int) ([]Story, error) {
	ids, err := fetchIDs(ctx, list)
	if err != nil {
		return nil, err
	}
	if limit < len(ids) {
		ids = ids[:limit]
	}

	fetched := make([]Story, len(ids))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(maxConcurrency)
	for i, id := range ids {
		g.Go(func() error {
			// A single item blip must not collapse the whole front page:
			// skip failed or deleted items, keep the rest in list order.
			s, err := fetchItem(ctx, id)
			if err != nil {
				log.Printf("item %d: %v", id, err)
				return nil
			}
			fetched[i] = s
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	stories := make([]Story, 0, len(fetched))
	for _, s := range fetched {
		if s.ID != 0 { // zero-value == fetch failed or deleted/null item
			stories = append(stories, s)
		}
	}
	return stories, nil
}
