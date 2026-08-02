package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

// baseURL is the HN Firebase API root. Overridden in tests.
var baseURL = "https://hacker-news.firebaseio.com/v0"

const (
	maxConcurrency         = 16
	maxUpstreamConcurrency = 32
	maxListJSONBytes       = 1 << 20
	maxItemJSONBytes       = 256 << 10
	maxAlgoliaJSONBytes    = 8 << 20
)

var httpClient = &http.Client{Timeout: 10 * time.Second}
var upstreamSlots = make(chan struct{}, maxUpstreamConcurrency)
var upstreamStats = struct {
	sync.Mutex
	requests      int64
	errors        int64
	latencyMicros int64
}{}

type upstreamError struct {
	Kind   string
	Status int
	Err    error
}

func (e *upstreamError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	if e.Status != 0 {
		return fmt.Sprintf("upstream status %d", e.Status)
	}
	return e.Kind
}

func (e *upstreamError) Unwrap() error { return e.Err }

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
	// Text is fetched from Firebase for inference only; comment/body content is
	// not part of the compact section API response.
	Text        string   `json:"-"`
	Tags        []string `json:"tags,omitempty"`
	ClusterSize int      `json:"cluster_size,omitempty"`
	Percentile  int      `json:"percentile,omitempty"`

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

// upstreamName returns a short identifier for the upstream service based on the URL.
func upstreamName(rawURL string) string {
	if strings.Contains(rawURL, "hacker-news.firebaseio.com") {
		return "firebase"
	}
	if strings.Contains(rawURL, "hn.algolia.com") {
		return "algolia"
	}
	return "unknown"
}

func getJSON(ctx context.Context, rawURL string, dest any, maxBytes int64) error {
	started := time.Now()
	defer func() {
		upstreamStats.Lock()
		upstreamStats.latencyMicros += time.Since(started).Microseconds()
		upstreamStats.Unlock()
	}()
	select {
	case upstreamSlots <- struct{}{}:
		defer func() { <-upstreamSlots }()
	case <-ctx.Done():
		return &upstreamError{Kind: "timeout", Err: ctx.Err()}
	}

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		upstreamStats.Lock()
		upstreamStats.requests++
		upstreamStats.Unlock()
		err := getJSONAttempt(ctx, rawURL, dest, maxBytes)
		if err == nil {
			return nil
		}
		lastErr = err
		var ue *upstreamError
		if !asUpstreamError(err, &ue) || ue.Status < 500 || ue.Status >= 600 || attempt == 1 {
			break
		}
		select {
		case <-time.After(25 * time.Millisecond):
		case <-ctx.Done():
			return &upstreamError{Kind: "timeout", Err: ctx.Err()}
		}
	}
	upstreamStats.Lock()
	upstreamStats.errors++
	upstreamStats.Unlock()
	return lastErr
}

func getJSONAttempt(ctx context.Context, rawURL string, dest any, maxBytes int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return &upstreamError{Kind: "invalid_input", Err: err}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		kind := "unavailable"
		if ctx.Err() != nil {
			kind = "timeout"
		}
		return &upstreamError{Kind: kind, Err: err}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		kind := "unavailable"
		if resp.StatusCode == http.StatusNotFound {
			kind = "not_found"
		}
		// Track upstream error.
		upstream := upstreamName(rawURL)
		trackUpstreamError(upstream, rawURL, resp.StatusCode)
		return &upstreamError{Kind: kind, Status: resp.StatusCode, Err: fmt.Errorf("GET %s: status %d", rawURL, resp.StatusCode)}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return &upstreamError{Kind: "unavailable", Err: err}
	}
	if int64(len(body)) > maxBytes {
		return &upstreamError{Kind: "unavailable", Err: fmt.Errorf("response body exceeds %d bytes", maxBytes)}
	}
	if err := json.Unmarshal(body, dest); err != nil {
		return &upstreamError{Kind: "unavailable", Err: err}
	}
	return nil
}

func asUpstreamError(err error, target **upstreamError) bool {
	return errors.As(err, target)
}

func fetchIDs(ctx context.Context, list string) ([]int, error) {
	var ids []int
	err := getJSON(ctx, fmt.Sprintf("%s/%s.json", baseURL, list), &ids, maxListJSONBytes)
	return ids, err
}

func fetchItem(ctx context.Context, id int) (Story, error) {
	// Keep Firebase's optional story body available to tag inference without
	// serializing it through the compact section API.
	var item struct {
		Story
		Text string `json:"text"`
	}
	err := getJSON(ctx, fmt.Sprintf("%s/item/%d.json", baseURL, id), &item, maxItemJSONBytes)
	item.Story.Text = item.Text
	return item.Story, err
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
