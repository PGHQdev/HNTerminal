package main

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeEmbedAssets lays out a fake model cache and returns its root.
func writeEmbedAssets(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, embedModelRepoDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestEmbedChecksumManifestCoversBothAssets(t *testing.T) {
	manifest, err := parseEmbedChecksums()
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest) != 2 {
		t.Fatalf("manifest has %d entries, want 2", len(manifest))
	}
	names := map[string]bool{}
	for _, entry := range manifest {
		if len(entry.sum) != 64 {
			t.Errorf("%s digest %q is not a sha256", entry.name, entry.sum)
		}
		names[entry.name] = true
	}
	for _, want := range []string{"model.onnx", "tokenizer.json"} {
		if !names[want] {
			t.Errorf("manifest is missing %s", want)
		}
	}
}

func TestVerifyEmbedAssetsRejectsMissingFile(t *testing.T) {
	root := writeEmbedAssets(t, nil)
	err := verifyEmbedAssets(filepath.Join(root, embedModelRepoDir))
	if err == nil {
		t.Fatal("verifyEmbedAssets = nil, want an error for an empty cache")
	}
	if !os.IsNotExist(err) {
		t.Fatalf("got %v, want a not-exist error", err)
	}
}

// A corrupt or wrong-version asset must fail closed. go-sentex treats a digest
// mismatch as a reason to re-download, which is exactly what the runtime
// container must never do.
func TestVerifyEmbedAssetsRejectsChecksumMismatch(t *testing.T) {
	root := writeEmbedAssets(t, map[string]string{
		"model.onnx":     "truncated download",
		"tokenizer.json": "truncated download",
	})
	err := verifyEmbedAssets(filepath.Join(root, embedModelRepoDir))
	if err == nil {
		t.Fatal("verifyEmbedAssets = nil, want a checksum error")
	}
	if !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("got %v, want a checksum error", err)
	}
}

// The 90MB happy path belongs to the embedmodel-tagged tests; here a synthetic
// manifest covers the same comparison without a fixture.
func TestVerifyChecksumsAcceptsMatchingFiles(t *testing.T) {
	root := writeEmbedAssets(t, map[string]string{"model.onnx": "weights"})
	dir := filepath.Join(root, embedModelRepoDir)
	sum, err := sha256File(filepath.Join(dir, "model.onnx"))
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyChecksums(dir, []embedChecksum{{sum: sum, name: "model.onnx"}}); err != nil {
		t.Fatalf("verifyChecksums = %v, want nil", err)
	}
	if err := verifyChecksums(dir, []embedChecksum{{sum: strings.Repeat("0", 64), name: "model.onnx"}}); err == nil {
		t.Fatal("verifyChecksums = nil, want a checksum error")
	}
}

func TestInitStoryEmbedderDegradesWhenAssetsMissing(t *testing.T) {
	t.Setenv("HNTERMINAL_EMBED_MODEL", t.TempDir())
	if emb := initStoryEmbedder(); emb != nil {
		t.Fatalf("initStoryEmbedder = %v, want nil when the model is absent", emb)
	}
}

func TestInitStoryEmbedderDegradesOnPartialAssets(t *testing.T) {
	root := writeEmbedAssets(t, map[string]string{"model.onnx": "not really a model"})
	t.Setenv("HNTERMINAL_EMBED_MODEL", root)
	if emb := initStoryEmbedder(); emb != nil {
		t.Fatalf("initStoryEmbedder = %v, want nil when the tokenizer is absent", emb)
	}
}

// countingTransport fails every request and records that it was asked.
type countingTransport struct{ requests []string }

func (c *countingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c.requests = append(c.requests, req.URL.String())
	return nil, errors.New("network disabled in tests")
}

// blockNetwork makes any outbound HTTP through the default client fail, and
// reports what was attempted. go-sentex downloads via http.DefaultClient.
func blockNetwork(t *testing.T) *countingTransport {
	t.Helper()
	tr := &countingTransport{}
	saved := http.DefaultTransport
	http.DefaultTransport = tr
	t.Cleanup(func() { http.DefaultTransport = saved })
	return tr
}

// The regression that matters: assets present but wrong. sentex.LoadModel reads
// a digest mismatch as damage worth repairing from HuggingFace, so without the
// checksum gate a corrupt file in the image becomes a network fetch at runtime.
func TestInitStoryEmbedderDegradesOnCorruptAssets(t *testing.T) {
	net := blockNetwork(t)
	root := writeEmbedAssets(t, map[string]string{
		"model.onnx":     "truncated download",
		"tokenizer.json": "{}",
	})
	t.Setenv("HNTERMINAL_EMBED_MODEL", root)

	if emb := initStoryEmbedder(); emb != nil {
		t.Fatalf("initStoryEmbedder = %v, want nil when the assets are corrupt", emb)
	}
	if len(net.requests) != 0 {
		t.Fatalf("corrupt assets triggered %v; the runtime must never fetch", net.requests)
	}
	// The cache must be left exactly as it was found.
	body, err := os.ReadFile(filepath.Join(root, embedModelRepoDir, "model.onnx"))
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "truncated download" {
		t.Fatal("model.onnx was rewritten; the corrupt asset triggered a download")
	}
}

func TestInitStoryEmbedderNeverFetchesWhenAssetsMissing(t *testing.T) {
	net := blockNetwork(t)
	t.Setenv("HNTERMINAL_EMBED_MODEL", t.TempDir())
	if emb := initStoryEmbedder(); emb != nil {
		t.Fatalf("initStoryEmbedder = %v, want nil", emb)
	}
	if len(net.requests) != 0 {
		t.Fatalf("missing assets triggered %v; the runtime must never fetch", net.requests)
	}
}

func TestEmbedModelRootPrecedence(t *testing.T) {
	t.Setenv("HNTERMINAL_EMBED_MODEL", "")
	t.Setenv("HF_HOME", "")
	if got := embedModelRoot(); got != defaultEmbedModelRoot {
		t.Fatalf("got %q, want %q", got, defaultEmbedModelRoot)
	}
	t.Setenv("HF_HOME", "/hf")
	if got := embedModelRoot(); got != "/hf" {
		t.Fatalf("got %q, want /hf", got)
	}
	t.Setenv("HNTERMINAL_EMBED_MODEL", "/explicit")
	if got := embedModelRoot(); got != "/explicit" {
		t.Fatalf("got %q, want /explicit", got)
	}
}
