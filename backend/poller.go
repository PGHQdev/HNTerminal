package main

import (
	"context"
	"database/sql"
	"log"
	"time"
)

// poller snapshots a ranked list's scores on a fixed interval — the only
// durable history in the system, and the basis for velocity (PRD §10).
type poller struct {
	db       *sql.DB
	interval time.Duration
	list     string
	depth    int
}

func (p *poller) run(ctx context.Context) {
	p.tick(ctx) // poll once on startup so there is data immediately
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

func (p *poller) tick(ctx context.Context) {
	now := time.Now().Unix()
	stories, err := assembleSection(ctx, p.list, p.depth)
	if err != nil {
		log.Printf("poll: %v", err)
		return
	}
	if err := recordStories(p.db, stories, now); err != nil {
		log.Printf("poll record: %v", err)
		return
	}
	pruned, err := pruneSnapshots(p.db, now)
	if err != nil {
		log.Printf("poll prune: %v", err)
	}
	log.Printf("poll: recorded %d stories, pruned %d snapshots", len(stories), pruned)
}
