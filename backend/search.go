package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/sync/singleflight"
)

// SearchHit is one story result from the Algolia proxy.
type SearchHit struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url,omitempty"`
	Points      int    `json:"points"`
	NumComments int    `json:"num_comments"`
	CreatedAtI  int64  `json:"created_at_i"`
	Author      string `json:"author"`
}

// SearchResponse is the public /api/search payload.
type SearchResponse struct {
	Hits    []SearchHit `json:"hits"`
	Page    int         `json:"page"`
	NbPages int         `json:"nbPages"`
}

type algoliaSearchResponse struct {
	Hits []struct {
		ObjectID    string `json:"objectID"`
		Title       string `json:"title"`
		URL         string `json:"url"`
		Points      int    `json:"points"`
		NumComments int    `json:"num_comments"`
		CreatedAtI  int64  `json:"created_at_i"`
		Author      string `json:"author"`
	} `json:"hits"`
	Page    int `json:"page"`
	NbPages int `json:"nbPages"`
}

var searchFlights singleflight.Group

func searchHandler(c *cache) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		q := strings.TrimSpace(req.URL.Query().Get("q"))
		if len(q) < 2 {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(SearchResponse{Hits: []SearchHit{}})
			return
		}
		page := 0
		if raw := req.URL.Query().Get("page"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
				page = n
			}
		}
		if cached := c.getSearch(req.Context(), q, page); cached != nil {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(cached)
			return
		}
		// Same-query bursts (launch-day crowds typing the same terms) collapse
		// to one Algolia call; the payload is cached for the stragglers.
		value, err, _ := searchFlights.Do(searchKey(q, page), func() (any, error) {
			resp, err := fetchAlgoliaSearch(req.Context(), q, page)
			if err != nil {
				return nil, err
			}
			payload, err := json.Marshal(resp)
			if err != nil {
				return nil, err
			}
			c.setSearch(req.Context(), q, page, payload)
			return payload, nil
		})
		if err != nil {
			writeUpstreamError(w, err, "search is temporarily unavailable")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(value.([]byte))
	}
}

func fetchAlgoliaSearch(ctx context.Context, q string, page int) (SearchResponse, error) {
	endpoint := fmt.Sprintf("%s/search?query=%s&tags=story&hitsPerPage=30&page=%d",
		algoliaBase, url.QueryEscape(q), page)
	var raw algoliaSearchResponse
	if err := getJSON(ctx, endpoint, &raw, maxAlgoliaJSONBytes); err != nil {
		return SearchResponse{}, err
	}
	hits := make([]SearchHit, 0, len(raw.Hits))
	for _, h := range raw.Hits {
		id, err := strconv.Atoi(h.ObjectID)
		if err != nil || id <= 0 || strings.TrimSpace(h.Title) == "" {
			continue
		}
		hits = append(hits, SearchHit{
			ID:          id,
			Title:       h.Title,
			URL:         h.URL,
			Points:      h.Points,
			NumComments: h.NumComments,
			CreatedAtI:  h.CreatedAtI,
			Author:      h.Author,
		})
	}
	return SearchResponse{Hits: hits, Page: raw.Page, NbPages: raw.NbPages}, nil
}
