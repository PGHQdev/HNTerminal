package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

type poller struct {
	db       *sql.DB
	cache    *cache
	interval time.Duration
	depth    int
	status   *pollStatus
	memory   *sectionMemory
}

func (p *poller) run(ctx context.Context) {
	p.tick(ctx)
	t := time.NewTicker(p.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.tick(ctx)
		}
	}
}

// pollAllSections fetches all six ranked lists, deduplicates their IDs, and
// fetches each unique item once. A list failure aborts the tick before any
// durable write; an individual deleted/transient item is skipped.
func pollAllSections(ctx context.Context, depth int) (map[string][]Story, error) {
	idsBySection := make(map[string][]int, len(sections))
	unique := make(map[int]struct{})
	for _, sec := range sections {
		ids, err := fetchIDs(ctx, sec.List)
		if err != nil {
			return nil, fmt.Errorf("fetch %s: %w", sec.Key, err)
		}
		if depth < len(ids) {
			ids = ids[:depth]
		}
		idsBySection[sec.Key] = ids
		for _, id := range ids {
			if id > 0 {
				unique[id] = struct{}{}
			}
		}
	}

	fetched := make(map[int]Story, len(unique))
	var mu sync.Mutex
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(maxConcurrency)
	for id := range unique {
		id := id
		g.Go(func() error {
			story, err := fetchItem(gctx, id)
			if err != nil {
				var upstream *upstreamError
				if errors.As(err, &upstream) && upstream.Kind == "not_found" {
					log.Printf("event=poll_deleted_item id=%d", id)
					return nil
				}
				log.Printf("poll item %d: %v", id, err)
				return err
			}
			mu.Lock()
			fetched[id] = story
			mu.Unlock()
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	result := make(map[string][]Story, len(sections))
	for _, sec := range sections {
		stories := make([]Story, 0, len(idsBySection[sec.Key]))
		for _, id := range idsBySection[sec.Key] {
			if story, ok := fetched[id]; ok && story.ID != 0 {
				stories = append(stories, story)
			}
		}
		result[sec.Key] = stories
	}
	return result, nil
}

func (p *poller) tick(ctx context.Context) {
	if p.status != nil {
		p.status.markAttempt()
	}
	started := time.Now()
	now := started.Unix()
	// Depth 500 makes a tick roughly five times the work it was at 100, so every
	// exit path reports how long it took and how much it moved — that cost has
	// to be visible before the interval is ever tightened.
	elapsedMillis := func() int64 { return time.Since(started).Milliseconds() }
	bySection, err := pollAllSections(ctx, p.depth)
	if err != nil {
		metrics.pollFailure.Add(1)
		if p.status != nil {
			p.status.markFailure(err)
		}
		log.Printf("event=poll_tick outcome=fetch_failed depth=%d duration_ms=%d err=%v", p.depth, elapsedMillis(), err)
		for _, sec := range sections {
			trackPollTick(sec.Key, 0, float64(time.Since(started).Milliseconds()), false)
		}
		return
	}
	unique := make(map[int]Story)
	for _, stories := range bySection {
		for _, story := range stories {
			unique[story.ID] = story
		}
	}
	all := make([]Story, 0, len(unique))
	for _, story := range unique {
		all = append(all, story)
	}
	if err := recordPollTick(p.db, bySection, now); err != nil {
		metrics.pollFailure.Add(1)
		if p.status != nil {
			p.status.markFailure(err)
		}
		durationMs := float64(time.Since(started).Milliseconds())
		log.Printf("event=poll_tick outcome=record_failed depth=%d stories=%d duration_ms=%d err=%v", p.depth, len(all), elapsedMillis(), err)
		for _, sec := range sections {
			trackPollTick(sec.Key, len(bySection[sec.Key]), durationMs, false)
		}
		return
	}
	for _, sec := range sections {
		stories := bySection[sec.Key]
		enrichStories(p.db, stories, now)
		if b, marshalErr := json.Marshal(stories); marshalErr == nil {
			p.cache.setSection(ctx, sec.Key, b)
			p.memory.set(sec.Key, b)
		}
	}
	pruned, err := pruneSnapshots(p.db, now)
	if err != nil {
		log.Printf("poll prune: %v", err)
	}
	if p.status != nil {
		p.status.markSuccess(time.Now())
	}
	metrics.pollSuccess.Add(1)
	metrics.snapshots.Add(int64(len(all)))
	log.Printf("event=poll_tick outcome=ok depth=%d stories=%d sections=%d pruned=%d duration_ms=%d", p.depth, len(all), len(bySection), pruned, elapsedMillis())
	// Track successful poll tick per section.
	durationMs := float64(time.Since(started).Milliseconds())
	for _, sec := range sections {
		trackPollTick(sec.Key, len(bySection[sec.Key]), durationMs, true)
	}
}
