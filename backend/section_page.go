package main

import (
	"fmt"
)

const (
	pageSize = 100
	maxPages = 5
	maxDepth = pageSize * maxPages

	// sectionRequestsPerOpen is what one section view can cost the shared
	// section/topics limiter: the topic counts plus every page the client
	// prefetches. It sizes the rate limit in main.go.
	sectionRequestsPerOpen = 1 + maxPages
	sectionRateBurst       = 30
	sectionRatePerMinute   = 120
)

type SectionPage struct {
	Stories    []Story `json:"stories"`
	Page       int     `json:"page"`
	PageSize   int     `json:"pageSize"`
	Total      int     `json:"total"`
	TotalPages int     `json:"totalPages"`
	HasMore    bool    `json:"hasMore"`
}

func paginateStories(all []Story, page int) (SectionPage, error) {
	if page < 0 || page >= maxPages {
		return SectionPage{}, fmt.Errorf("invalid page")
	}
	total := len(all)
	if total > maxDepth {
		all = all[:maxDepth]
		total = maxDepth
	}
	totalPages := (total + pageSize - 1) / pageSize
	if total == 0 {
		totalPages = 0
	}
	if totalPages > maxPages {
		totalPages = maxPages
	}
	start := page * pageSize
	if start >= total {
		return SectionPage{Stories: []Story{}, Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages, HasMore: false}, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return SectionPage{
		Stories:    all[start:end],
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
		HasMore:    page+1 < totalPages,
	}, nil
}
