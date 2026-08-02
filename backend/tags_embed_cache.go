package main

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
)

// cachingEmbedder memoizes Embed results by content hash so unchanged titles
// across poll ticks do not re-run MiniLM.
type cachingEmbedder struct {
	inner Embedder
	mu    sync.Mutex
	cache map[string][]float32
}

func NewCachingEmbedder(inner Embedder) Embedder {
	if inner == nil {
		return nil
	}
	return &cachingEmbedder{inner: inner, cache: make(map[string][]float32)}
}

func (c *cachingEmbedder) Embed(text string) ([]float32, error) {
	sum := sha256.Sum256([]byte(text))
	key := hex.EncodeToString(sum[:])

	c.mu.Lock()
	if v, ok := c.cache[key]; ok {
		out := make([]float32, len(v))
		copy(out, v)
		c.mu.Unlock()
		return out, nil
	}
	c.mu.Unlock()

	v, err := c.inner.Embed(text)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.cache[key] = append([]float32(nil), v...)
	c.mu.Unlock()
	return v, nil
}
