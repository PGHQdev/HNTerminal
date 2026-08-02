package sentex

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
)

// ----------------------------------------------------------------------------
// Test helpers
// ----------------------------------------------------------------------------

// sha256Hex returns the lowercase hex-encoded SHA256 digest of data.
func sha256Hex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// assertNoTempFiles fails the test if any entry directly inside dir has ".tmp."
// in its name, indicating a leftover temporary download file.
func assertNoTempFiles(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return // directory doesn't exist — certainly no temp files
		}
		t.Fatalf("assertNoTempFiles: ReadDir(%q): %v", dir, err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp.") {
			t.Errorf("leftover temp file in %q: %s", dir, e.Name())
		}
	}
}

// ----------------------------------------------------------------------------
// Happy path: fresh download
// ----------------------------------------------------------------------------

// TestEnsureFile_HappyPath is the primary acceptance-criteria test: an
// httptest.Server serves a known body; after ensureFile completes, destPath
// contains exactly those bytes, no error is returned, and no .tmp.* files
// remain in the directory.
func TestEnsureFile_HappyPath(t *testing.T) {
	body := []byte("hello, go-sentex downloader")
	checksum := sha256Hex(body)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "file.bin")

	if err := ensureFile(context.Background(), srv.URL, destPath, checksum, nil); err != nil {
		t.Fatalf("ensureFile() error = %v; want nil", err)
	}

	got, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", destPath, err)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("file contents = %q; want %q", got, body)
	}
	assertNoTempFiles(t, dir)
}

// TestEnsureFile_HappyPath_EmptyChecksum verifies that when wantSHA256 is the
// empty string the file is downloaded and written successfully without any
// checksum verification.
func TestEnsureFile_HappyPath_EmptyChecksum(t *testing.T) {
	body := []byte("no checksum required for this download")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "file.bin")

	if err := ensureFile(context.Background(), srv.URL, destPath, "", nil); err != nil {
		t.Fatalf("ensureFile() error = %v; want nil", err)
	}

	got, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", destPath, err)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("file contents = %q; want %q", got, body)
	}
	assertNoTempFiles(t, dir)
}

// ----------------------------------------------------------------------------
// Parent directory creation
// ----------------------------------------------------------------------------

// TestEnsureFile_CreatesParentDirectory verifies that ensureFile calls
// os.MkdirAll on the parent of destPath so that callers do not need to
// pre-create the directory hierarchy.
func TestEnsureFile_CreatesParentDirectory(t *testing.T) {
	body := []byte("mkdir test content")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	// Nest the destination three levels deep so all intermediate dirs must be
	// created by ensureFile itself.
	base := t.TempDir()
	destPath := filepath.Join(base, "a", "b", "c", "output.bin")

	if err := ensureFile(context.Background(), srv.URL, destPath, "", nil); err != nil {
		t.Fatalf("ensureFile() error = %v; want nil", err)
	}

	if _, statErr := os.Stat(destPath); os.IsNotExist(statErr) {
		t.Errorf("destPath %q does not exist; ensureFile must create parent directories", destPath)
	}
}

// TestEnsureFile_ParentDirMode verifies that the parent directory created by
// ensureFile uses permission bits 0o755, matching the spec requirement.
//
// The test temporarily clears the process umask to 0 so that os.MkdirAll's
// mode argument is applied verbatim — without this, a non-standard umask (e.g.
// 002 or 027) would produce different bits and cause a false failure.
//
// Skipped on Windows: Unix-style permission bits are not applicable there.
func TestEnsureFile_ParentDirMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits are not applicable on Windows")
	}

	body := []byte("mode check")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	// Hold umask at 0 for the duration of this test, then restore it.
	old := syscall.Umask(0)
	t.Cleanup(func() { syscall.Umask(old) })

	base := t.TempDir()
	newDir := filepath.Join(base, "newparent")
	destPath := filepath.Join(newDir, "output.bin")

	if err := ensureFile(context.Background(), srv.URL, destPath, "", nil); err != nil {
		t.Fatalf("ensureFile() error = %v; want nil", err)
	}

	info, err := os.Stat(newDir)
	if err != nil {
		t.Fatalf("Stat(%q): %v", newDir, err)
	}
	// 0o755 allows owner rwx, group rx, other rx.
	const wantPerm = os.FileMode(0o755)
	if got := info.Mode().Perm(); got != wantPerm {
		t.Errorf("parent dir mode = %04o; want %04o", got, wantPerm)
	}
}

// ----------------------------------------------------------------------------
// Pre-existing file: checksum match — skip download
// ----------------------------------------------------------------------------

// TestEnsureFile_PreExistingMatchingChecksum is an acceptance-criteria test:
// when destPath already exists and its SHA256 matches wantSHA256, no HTTP
// request may be made. A request counter on the test server asserts this.
func TestEnsureFile_PreExistingMatchingChecksum(t *testing.T) {
	body := []byte("already cached content — do not re-download")
	checksum := sha256Hex(body)

	var reqCount int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&reqCount, 1)
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "cached.bin")
	if err := os.WriteFile(destPath, body, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if err := ensureFile(context.Background(), srv.URL, destPath, checksum, nil); err != nil {
		t.Fatalf("ensureFile() error = %v; want nil", err)
	}

	if n := atomic.LoadInt32(&reqCount); n != 0 {
		t.Errorf("HTTP requests made = %d; want 0 (file cached with matching checksum)", n)
	}
}

// ----------------------------------------------------------------------------
// Pre-existing file: checksum mismatch — re-download
// ----------------------------------------------------------------------------

// TestEnsureFile_PreExistingMismatchedChecksum is an acceptance-criteria test:
// when destPath exists but its SHA256 does not match wantSHA256, the file must
// be treated as corrupt and re-downloaded. The final file must contain the
// newly downloaded bytes.
func TestEnsureFile_PreExistingMismatchedChecksum(t *testing.T) {
	freshBody := []byte("fresh content from server")
	freshChecksum := sha256Hex(freshBody)
	staleBody := []byte("corrupt/stale content that does not match")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(freshBody)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "stale.bin")
	if err := os.WriteFile(destPath, staleBody, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if err := ensureFile(context.Background(), srv.URL, destPath, freshChecksum, nil); err != nil {
		t.Fatalf("ensureFile() error = %v; want nil", err)
	}

	got, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", destPath, err)
	}
	if !bytes.Equal(got, freshBody) {
		t.Errorf("file contents after re-download = %q; want %q", got, freshBody)
	}
	assertNoTempFiles(t, dir)
}

// ----------------------------------------------------------------------------
// Pre-existing file: empty checksum — skip download unconditionally
// ----------------------------------------------------------------------------

// TestEnsureFile_PreExistingFile_EmptyChecksum is an acceptance-criteria test:
// when wantSHA256 is empty and destPath already exists, ensureFile must trust
// the existing file and make no HTTP request.
func TestEnsureFile_PreExistingFile_EmptyChecksum(t *testing.T) {
	body := []byte("trusted existing content — no verification needed")

	var reqCount int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&reqCount, 1)
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "trusted.bin")
	if err := os.WriteFile(destPath, body, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if err := ensureFile(context.Background(), srv.URL, destPath, "", nil); err != nil {
		t.Fatalf("ensureFile() error = %v; want nil", err)
	}

	if n := atomic.LoadInt32(&reqCount); n != 0 {
		t.Errorf("HTTP requests made = %d; want 0 (file exists with empty wantSHA256)", n)
	}
}

// ----------------------------------------------------------------------------
// HTTP non-2xx responses
// ----------------------------------------------------------------------------

// TestEnsureFile_404Response is an acceptance-criteria test: a 404 response
// must return an error, leave no destPath, and leave no .tmp.* files.
func TestEnsureFile_404Response(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "notfound.bin")

	err := ensureFile(context.Background(), srv.URL, destPath, "", nil)
	if err == nil {
		t.Fatal("ensureFile() error = nil; want non-nil error for 404 response")
	}
	if _, statErr := os.Stat(destPath); !os.IsNotExist(statErr) {
		t.Errorf("destPath %q must not exist after 404 error", destPath)
	}
	assertNoTempFiles(t, dir)
}

// TestEnsureFile_500Response is an acceptance-criteria test: a 500 response
// must return an error, leave no destPath, and leave no .tmp.* files.
func TestEnsureFile_500Response(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "servererr.bin")

	err := ensureFile(context.Background(), srv.URL, destPath, "", nil)
	if err == nil {
		t.Fatal("ensureFile() error = nil; want non-nil error for 500 response")
	}
	if _, statErr := os.Stat(destPath); !os.IsNotExist(statErr) {
		t.Errorf("destPath %q must not exist after 500 error", destPath)
	}
	assertNoTempFiles(t, dir)
}

// TestEnsureFile_NonSuccessStatus_ErrorIncludesCode verifies that the error
// returned for a non-2xx HTTP response includes the numeric status code,
// enabling callers to diagnose the failure without inspecting logs.
func TestEnsureFile_NonSuccessStatus_ErrorIncludesCode(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantInErr  string
	}{
		{"404 not found", http.StatusNotFound, "404"},
		{"500 server error", http.StatusInternalServerError, "500"},
		{"403 forbidden", http.StatusForbidden, "403"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			}))
			defer srv.Close()

			dir := t.TempDir()
			destPath := filepath.Join(dir, "status.bin")

			err := ensureFile(context.Background(), srv.URL, destPath, "", nil)
			if err == nil {
				t.Fatalf("ensureFile() error = nil; want non-nil for status %d", tt.statusCode)
			}
			if !strings.Contains(err.Error(), tt.wantInErr) {
				t.Errorf("error = %q; want it to contain %q", err.Error(), tt.wantInErr)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// Checksum mismatch on fresh download
// ----------------------------------------------------------------------------

// TestEnsureFile_ChecksumMismatch_FreshDownload is an acceptance-criteria test:
// when the downloaded bytes' SHA256 does not match wantSHA256, ensureFile must
// return an error, leave no destPath, and leave no .tmp.* files.
func TestEnsureFile_ChecksumMismatch_FreshDownload(t *testing.T) {
	body := []byte("server sends these bytes")
	wrongChecksum := sha256Hex([]byte("completely different bytes"))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "mismatch.bin")

	err := ensureFile(context.Background(), srv.URL, destPath, wrongChecksum, nil)
	if err == nil {
		t.Fatal("ensureFile() error = nil; want non-nil for checksum mismatch")
	}
	if _, statErr := os.Stat(destPath); !os.IsNotExist(statErr) {
		t.Errorf("destPath %q must not exist after checksum mismatch", destPath)
	}
	assertNoTempFiles(t, dir)
}

// TestEnsureFile_ChecksumMismatch_ErrorNamesHashes is an acceptance-criteria
// test: the error returned on checksum mismatch must name both the expected
// hash (wantSHA256) and the actual hash of the downloaded file so the operator
// can diagnose which value is wrong.
func TestEnsureFile_ChecksumMismatch_ErrorNamesHashes(t *testing.T) {
	body := []byte("the bytes that were actually downloaded")
	actualChecksum := sha256Hex(body)
	expectedChecksum := sha256Hex([]byte("what the caller expected"))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "hashes.bin")

	err := ensureFile(context.Background(), srv.URL, destPath, expectedChecksum, nil)
	if err == nil {
		t.Fatal("ensureFile() error = nil; want non-nil for checksum mismatch")
	}

	errMsg := err.Error()
	if !strings.Contains(errMsg, actualChecksum) {
		t.Errorf("error %q does not contain actual hash %q", errMsg, actualChecksum)
	}
	if !strings.Contains(errMsg, expectedChecksum) {
		t.Errorf("error %q does not contain expected hash %q", errMsg, expectedChecksum)
	}
}

// ----------------------------------------------------------------------------
// Context cancellation mid-download
// ----------------------------------------------------------------------------

// TestEnsureFile_ContextCancellation is an acceptance-criteria test: cancelling
// ctx while the response body is being read must cause ensureFile to return
// context.Canceled, leave no destPath, and leave no .tmp.* files.
//
// The test server sends a small first chunk and flushes it so the client is
// provably mid-transfer before cancellation occurs, then blocks until the
// client disconnects.
func TestEnsureFile_ContextCancellation(t *testing.T) {
	// firstChunkSent is closed once the server has flushed the initial data,
	// giving the test a reliable synchronization point before cancellation.
	firstChunkSent := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Advertise a large body so the client's io.Copy will keep reading.
		w.Header().Set("Content-Length", "10000000")
		w.WriteHeader(http.StatusOK)

		if f, ok := w.(http.Flusher); ok {
			w.Write(bytes.Repeat([]byte("x"), 512))
			f.Flush()
		}

		// Signal the test that data is in flight, then hold the connection open
		// until the client's context is cancelled.
		select {
		case <-firstChunkSent:
			// already signalled
		default:
			close(firstChunkSent)
		}
		<-r.Context().Done()
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "cancel.bin")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- ensureFile(ctx, srv.URL, destPath, "", nil)
	}()

	// Wait until the server has begun sending data, then cancel the context.
	<-firstChunkSent
	cancel()

	err := <-errCh
	if err == nil {
		t.Fatal("ensureFile() error = nil; want non-nil after context cancellation")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("ensureFile() error = %v; want errors.Is(err, context.Canceled) == true", err)
	}
	if _, statErr := os.Stat(destPath); !os.IsNotExist(statErr) {
		t.Errorf("destPath %q must not exist after context cancellation", destPath)
	}
	assertNoTempFiles(t, dir)
}

// ----------------------------------------------------------------------------
// Concurrency: five simultaneous calls, same URL and destPath
// ----------------------------------------------------------------------------

// TestEnsureFile_Concurrency is an acceptance-criteria test: five goroutines
// call ensureFile simultaneously with the same URL and destPath. All must
// return nil, the final file must contain the expected bytes, and no .tmp.*
// temp files may remain. Redundant downloads are acceptable; corruption is not.
func TestEnsureFile_Concurrency(t *testing.T) {
	body := []byte("concurrent download target — last writer wins but all must agree")
	checksum := sha256Hex(body)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "concurrent.bin")

	const numGoroutines = 5
	errs := make([]error, numGoroutines)

	// barrier lets all goroutines be released at once to maximise contention.
	barrier := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		i := i
		go func() {
			defer wg.Done()
			<-barrier
			errs[i] = ensureFile(context.Background(), srv.URL, destPath, checksum, nil)
		}()
	}

	close(barrier) // release all goroutines simultaneously
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Errorf("goroutine %d: ensureFile() error = %v; want nil", i, err)
		}
	}

	got, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", destPath, err)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("final file contents mismatch: got %d bytes, want %d bytes", len(got), len(body))
	}
	assertNoTempFiles(t, dir)
}

// ----------------------------------------------------------------------------
// Progress writer
// ----------------------------------------------------------------------------

// TestEnsureFile_NilProgress_NoPanic verifies that passing nil as the progress
// io.Writer does not panic and that the download completes normally. Spec:
// "If progress is nil, do not write anywhere and do not panic."
func TestEnsureFile_NilProgress_NoPanic(t *testing.T) {
	body := []byte("nil progress writer test")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "nil_progress.bin")

	// The only assertion is that this does not panic.
	if err := ensureFile(context.Background(), srv.URL, destPath, "", nil); err != nil {
		t.Fatalf("ensureFile() with nil progress error = %v; want nil", err)
	}
}

// TestEnsureFile_NonNilProgress_ReceivesOutput verifies that when a non-nil
// io.Writer is provided as the progress argument, at least one human-readable
// progress line is written to it during a completed download.
func TestEnsureFile_NonNilProgress_ReceivesOutput(t *testing.T) {
	// Use a body large enough to trigger at least one progress report.
	body := bytes.Repeat([]byte("progress block"), 4096) // ~56 KB
	checksum := sha256Hex(body)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "progress.bin")

	var buf bytes.Buffer
	if err := ensureFile(context.Background(), srv.URL, destPath, checksum, &buf); err != nil {
		t.Fatalf("ensureFile() error = %v; want nil", err)
	}

	if buf.Len() == 0 {
		t.Error("progress writer received no output; want at least one progress line written during download")
	}
}

// TestEnsureFile_NonNilProgress_FailedDownload_NoProgressPanic verifies that
// a progress writer does not panic when ensureFile encounters a server error.
func TestEnsureFile_NonNilProgress_FailedDownload_NoProgressPanic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "errprogress.bin")

	var buf bytes.Buffer
	// Must not panic; error is expected.
	_ = ensureFile(context.Background(), srv.URL, destPath, "", &buf)
}

// ----------------------------------------------------------------------------
// Idempotency: calling ensureFile twice is safe
// ----------------------------------------------------------------------------

// TestEnsureFile_Idempotent verifies that calling ensureFile a second time
// when the file already exists with a matching checksum is a no-op: it returns
// nil and the file remains unchanged.
func TestEnsureFile_Idempotent(t *testing.T) {
	body := []byte("idempotent content")
	checksum := sha256Hex(body)

	var reqCount int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&reqCount, 1)
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	destPath := filepath.Join(dir, "idempotent.bin")

	// First call: download the file.
	if err := ensureFile(context.Background(), srv.URL, destPath, checksum, nil); err != nil {
		t.Fatalf("first ensureFile() error = %v; want nil", err)
	}

	firstReqCount := atomic.LoadInt32(&reqCount)

	// Second call: file already exists with matching checksum — must skip.
	if err := ensureFile(context.Background(), srv.URL, destPath, checksum, nil); err != nil {
		t.Fatalf("second ensureFile() error = %v; want nil", err)
	}

	if got := atomic.LoadInt32(&reqCount); got != firstReqCount {
		t.Errorf("second call made %d additional HTTP requests; want 0", got-firstReqCount)
	}

	got, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("file contents changed after second call; want unchanged")
	}
	assertNoTempFiles(t, dir)
}
