//go:build race

package sentex_test

import (
	"fmt"
	"sync"
	"testing"
)

// TestEmbed_Race launches goroutines that concurrently call Embed to exercise
// the race detector. Parameters are intentionally small: the simplego backend
// serializes calls through a mutex, so each call is sequential; 4×5 = 20 total
// calls completes in well under a minute on any machine.
//
// Run with: CGO_ENABLED=1 go test -race -run TestEmbed_Race ./...
func TestEmbed_Race(t *testing.T) {
	m := getSharedModel(t)

	const goroutines = 4
	const callsPerGoroutine = 5
	inputs := []string{
		"the quick brown fox",
		"sentence embeddings",
		"goroutine-safe inference",
		"parallel computation in Go",
	}

	var wg sync.WaitGroup
	wg.Add(goroutines)
	errCh := make(chan string, goroutines*callsPerGoroutine)

	for g := range goroutines {
		go func(id int) {
			defer wg.Done()
			for i := range callsPerGoroutine {
				text := inputs[(id+i)%len(inputs)]
				vec, err := m.Embed(text)
				if err != nil {
					errCh <- fmt.Sprintf("goroutine %d call %d Embed(%q): %v", id, i, text, err)
					return
				}
				if len(vec) != embeddingDim {
					errCh <- fmt.Sprintf("goroutine %d call %d: len=%d want %d", id, i, len(vec), embeddingDim)
					return
				}
			}
		}(g)
	}

	wg.Wait()
	close(errCh)
	for msg := range errCh {
		t.Error(msg)
	}
}
