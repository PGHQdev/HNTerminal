package sentex

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
)

// progressInterval is the minimum number of bytes between consecutive progress
// report lines written to the progress io.Writer.
const progressInterval = 4096

// ensureFile fetches the resource at url and saves it to destPath. When
// wantSHA256 is non-empty the file's SHA256 is verified after download; a
// mismatch causes a re-download. Downloads land in a unique temp file that is
// renamed atomically into place only after a successful, verified transfer.
//
// Pre-existing file behaviour:
//   - wantSHA256 empty  → return nil immediately (trust the file)
//   - wantSHA256 matches → return nil immediately (cached and verified)
//   - wantSHA256 differs → discard and re-download
//
// If progress is non-nil, human-readable progress lines are written to it
// periodically during the download. If progress is nil no output is produced.
//
// It is safe to call concurrently for the same destPath. Redundant downloads
// are acceptable; file corruption is not (atomic rename guarantees this).
//
// Uses only Go stdlib. CGo-free.
func ensureFile(ctx context.Context, url, destPath, wantSHA256 string, progress io.Writer) error {
	// Fast path: file already exists — check checksum (or trust unconditionally).
	if info, err := os.Stat(destPath); err == nil && info.Mode().IsRegular() {
		if wantSHA256 == "" {
			return nil // no checksum requested; trust the existing file
		}
		gotHash, err := sha256File(destPath)
		if err != nil {
			return fmt.Errorf("ensureFile: verify existing file: %w", err)
		}
		if gotHash == wantSHA256 {
			return nil // cached and verified; skip download
		}
		// Checksum mismatch — treat as corrupt and re-download below.
	}

	// Ensure the parent directory exists with the canonical 0o755 mode.
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("ensureFile: create parent directory: %w", err)
	}

	// Create a unique temp file in the same directory so that os.Rename is
	// guaranteed to be atomic (same filesystem).
	baseName := filepath.Base(destPath)
	tmpName := fmt.Sprintf("%s.tmp.%d.%d", baseName, os.Getpid(), rand.Int63())
	tmpPath := filepath.Join(dir, tmpName)

	tmpFile, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("ensureFile: create temp file: %w", err)
	}

	// removeTmp closes and removes the temp file on any error path. Only call
	// this before tmpFile has been explicitly closed; after the explicit close
	// use os.Remove(tmpPath) directly to avoid a double-close.
	removeTmp := func() {
		tmpFile.Close()
		os.Remove(tmpPath)
	}

	// Issue the HTTP GET, forwarding the caller's context so cancellation works.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		removeTmp()
		return fmt.Errorf("ensureFile: create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		removeTmp()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("ensureFile: HTTP GET: %w", err)
	}
	defer resp.Body.Close()

	// Reject non-2xx responses; include the numeric status code in the error.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		removeTmp()
		return fmt.Errorf("ensureFile: unexpected HTTP status %d", resp.StatusCode)
	}

	// Stream: response body → SHA256 hash + temp file, with optional progress.
	h := sha256.New()
	var src io.Reader = resp.Body
	if progress != nil {
		src = &progressReader{
			r:          resp.Body,
			w:          progress,
			total:      resp.ContentLength,
			nextReport: progressInterval,
		}
	}

	if _, err := io.Copy(io.MultiWriter(tmpFile, h), src); err != nil {
		removeTmp()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("ensureFile: download body: %w", err)
	}

	// Flush OS buffers by closing before rename.
	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("ensureFile: close temp file: %w", err)
	}

	// Verify checksum if one was requested.
	if wantSHA256 != "" {
		gotHash := hex.EncodeToString(h.Sum(nil))
		if gotHash != wantSHA256 {
			os.Remove(tmpPath)
			return fmt.Errorf("ensureFile: checksum mismatch: want %s got %s", wantSHA256, gotHash)
		}
	}

	// Atomic rename: last writer wins; every writer produces a verified file so
	// no corruption is possible even under concurrent calls.
	if err := os.Rename(tmpPath, destPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("ensureFile: install file: %w", err)
	}

	return nil
}

// sha256File returns the lowercase hex-encoded SHA256 digest of the named file.
func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// progressReader wraps an io.Reader and writes a human-readable progress line
// to w after every progressInterval bytes read.
type progressReader struct {
	r          io.Reader
	w          io.Writer
	total      int64 // resp.ContentLength; -1 when the server omits Content-Length
	read       int64
	nextReport int64
}

func (pr *progressReader) Read(p []byte) (int, error) {
	n, err := pr.r.Read(p)
	pr.read += int64(n)
	if pr.read >= pr.nextReport {
		pr.nextReport = pr.read + progressInterval
		if pr.total > 0 {
			fmt.Fprintf(pr.w, "downloaded %d of %d bytes\n", pr.read, pr.total)
		} else {
			fmt.Fprintf(pr.w, "downloaded %d bytes\n", pr.read)
		}
	}
	return n, err
}
