package sentex_test

import (
	"errors"
	"math"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	sentex "github.com/edgetools/go-sentex"
)

// embeddingDim is the expected output dimension for all-MiniLM-L6-v2.
const embeddingDim = 384

// ----------------------------------------------------------------------------
// Shared model: loaded once for all integration tests
// ----------------------------------------------------------------------------

// sharedModel is a single *Model loaded on demand and reused across tests to
// avoid redundant model-loading latency. It is nil when -short is set.
var (
	sharedModelOnce sync.Once
	sharedModel     *sentex.Model
	sharedModelErr  error
)

// getSharedModel returns the package-level model instance, calling LoadModel
// on the first invocation. It skips the test if -short is set, and fails the
// test if LoadModel returns an error.
func getSharedModel(t *testing.T) *sentex.Model {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test requiring model in short mode")
	}
	sharedModelOnce.Do(func() {
		sharedModel, sharedModelErr = sentex.LoadModel()
	})
	if sharedModelErr != nil {
		t.Fatalf("LoadModel() failed: %v", sharedModelErr)
	}
	return sharedModel
}

// ----------------------------------------------------------------------------
// Helper functions
// ----------------------------------------------------------------------------

// cosineSim computes the cosine similarity between two float32 vectors.
func cosineSim(a, b []float32) float64 {
	var dot, normA, normB float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

// l2Norm returns the Euclidean norm of a float32 vector.
func l2Norm(v []float32) float64 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	return math.Sqrt(sum)
}

// isAllZeros reports whether every element of v is exactly zero.
func isAllZeros(v []float32) bool {
	for _, x := range v {
		if x != 0 {
			return false
		}
	}
	return true
}

// blockedTransport is an http.RoundTripper that refuses every request.
// Use it to verify that a code-path makes no outbound network calls.
type blockedTransport struct{}

func (blockedTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("network blocked by test: unexpected HTTP request")
}

// ----------------------------------------------------------------------------
// CGO-free build
// ----------------------------------------------------------------------------

// TestBuildNoCGO verifies that the package builds successfully with
// CGO_ENABLED=0, satisfying the core project constraint of zero CGo
// dependencies.
func TestBuildNoCGO(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping subprocess build test in short mode")
	}
	cmd := exec.Command("go", "build", "./...")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("CGO_ENABLED=0 go build ./... failed:\n%s", out)
	}
}

// ----------------------------------------------------------------------------
// LoadModel: cold cache
// ----------------------------------------------------------------------------

// TestLoadModel_ColdCache verifies that LoadModel downloads both model files
// and returns a working model when the HF cache is empty. It isolates the
// download by redirecting HF_HOME to a fresh temporary directory.
func TestLoadModel_ColdCache(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping cold-cache download test in short mode")
	}
	tmpDir := t.TempDir()
	t.Setenv("HF_HOME", tmpDir)

	m, err := sentex.LoadModel()
	if err != nil {
		t.Fatalf("LoadModel() returned error on cold cache: %v", err)
	}
	if m == nil {
		t.Fatal("LoadModel() returned nil model")
	}

	// A working model must embed text correctly.
	vec, err := m.Embed("hello")
	if err != nil {
		t.Fatalf("Embed() after cold-cache load returned error: %v", err)
	}
	if len(vec) != embeddingDim {
		t.Errorf("Embed() len = %d, want %d", len(vec), embeddingDim)
	}
}

// ----------------------------------------------------------------------------
// LoadModel: warm cache (no network)
// ----------------------------------------------------------------------------

// TestLoadModel_WarmCache verifies that LoadModel makes no outbound network
// calls when both model files are already present in the HF cache. It blocks
// http.DefaultTransport after ensuring the cache is warm.
func TestLoadModel_WarmCache(t *testing.T) {
	// Ensure the model is cached before we block the network.
	getSharedModel(t)

	orig := http.DefaultTransport
	http.DefaultTransport = blockedTransport{}
	defer func() { http.DefaultTransport = orig }()

	_, err := sentex.LoadModel()
	if err != nil {
		t.Fatalf("LoadModel() failed with network blocked (expected warm-cache hit): %v", err)
	}
}

// ----------------------------------------------------------------------------
// Dimensions
// ----------------------------------------------------------------------------

// TestModel_Dimensions verifies that Dimensions returns 384 for
// all-MiniLM-L6-v2.
func TestModel_Dimensions(t *testing.T) {
	m := getSharedModel(t)
	if got := m.Dimensions(); got != embeddingDim {
		t.Errorf("Dimensions() = %d, want %d", got, embeddingDim)
	}
}

// ----------------------------------------------------------------------------
// Embed
// ----------------------------------------------------------------------------

// TestEmbed_Returns384Dims verifies that Embed returns a slice of the correct
// length for a normal non-empty input.
func TestEmbed_Returns384Dims(t *testing.T) {
	m := getSharedModel(t)
	vec, err := m.Embed("hello world")
	if err != nil {
		t.Fatalf("Embed() returned error: %v", err)
	}
	if len(vec) != embeddingDim {
		t.Errorf("len(Embed()) = %d, want %d", len(vec), embeddingDim)
	}
}

// TestEmbed_L2Normalized verifies that every embedding returned by Embed is
// unit-normalized: its Euclidean norm must be within 1e-5 of 1.0.
func TestEmbed_L2Normalized(t *testing.T) {
	m := getSharedModel(t)
	inputs := []string{
		"hello world",
		"deployment strategy",
		"go is a fast compiled language",
	}
	for _, text := range inputs {
		vec, err := m.Embed(text)
		if err != nil {
			t.Fatalf("Embed(%q) returned error: %v", text, err)
		}
		if norm := l2Norm(vec); math.Abs(norm-1.0) > 1e-5 {
			t.Errorf("Embed(%q) norm = %f, want 1.0 (±1e-5)", text, norm)
		}
	}
}

// TestEmbed_Determinism verifies that two successive calls to Embed with the
// same input return element-wise equal slices (each element within 1e-6).
func TestEmbed_Determinism(t *testing.T) {
	m := getSharedModel(t)
	const text = "sentence embeddings are deterministic"
	v1, err := m.Embed(text)
	if err != nil {
		t.Fatalf("Embed() first call returned error: %v", err)
	}
	v2, err := m.Embed(text)
	if err != nil {
		t.Fatalf("Embed() second call returned error: %v", err)
	}
	if len(v1) != len(v2) {
		t.Fatalf("Embed() returned slices of different lengths: %d vs %d", len(v1), len(v2))
	}
	for i := range v1 {
		if diff := math.Abs(float64(v1[i]) - float64(v2[i])); diff > 1e-6 {
			t.Errorf("element[%d]: v1=%f v2=%f diff=%e (want ≤1e-6)", i, v1[i], v2[i], diff)
		}
	}
}

// TestEmbed_SemanticSanity verifies that semantically related texts score
// higher cosine similarity than unrelated texts:
//
//	cosine(Embed("cat"), Embed("kitten")) > cosine(Embed("cat"), Embed("airplane"))
func TestEmbed_SemanticSanity(t *testing.T) {
	m := getSharedModel(t)
	embedOrFatal := func(text string) []float32 {
		t.Helper()
		vec, err := m.Embed(text)
		if err != nil {
			t.Fatalf("Embed(%q) returned error: %v", text, err)
		}
		return vec
	}

	cat := embedOrFatal("cat")
	kitten := embedOrFatal("kitten")
	airplane := embedOrFatal("airplane")

	simCatKitten := cosineSim(cat, kitten)
	simCatAirplane := cosineSim(cat, airplane)
	if simCatKitten <= simCatAirplane {
		t.Errorf(
			"semantic sanity failed: cosine(cat,kitten)=%f should be > cosine(cat,airplane)=%f",
			simCatKitten, simCatAirplane,
		)
	}
}

// TestEmbed_EmptyString verifies that Embed("") returns a length-384 all-zero
// vector with a nil error, without triggering tokenization or inference.
func TestEmbed_EmptyString(t *testing.T) {
	m := getSharedModel(t)
	vec, err := m.Embed("")
	if err != nil {
		t.Fatalf(`Embed("") returned error: %v`, err)
	}
	if len(vec) != embeddingDim {
		t.Errorf(`Embed("") len = %d, want %d`, len(vec), embeddingDim)
	}
	if !isAllZeros(vec) {
		t.Error(`Embed("") returned non-zero vector; want all-zero vector`)
	}
}

// TestEmbed_VeryLongInput verifies that Embed does not panic on very long
// input. The tokenizer's truncation must handle inputs that exceed the model's
// context window.
func TestEmbed_VeryLongInput(t *testing.T) {
	m := getSharedModel(t)
	// ~10 000 characters — well beyond the 256-token context window.
	longText := strings.Repeat("go sentence embeddings ", 500)
	vec, err := m.Embed(longText)
	if err != nil {
		t.Fatalf("Embed(longText) returned error: %v", err)
	}
	if len(vec) != embeddingDim {
		t.Errorf("Embed(longText) len = %d, want %d", len(vec), embeddingDim)
	}
}

// ----------------------------------------------------------------------------
// EmbedBatch
// ----------------------------------------------------------------------------

// TestEmbedBatch_Nil verifies that EmbedBatch(nil) returns a non-nil empty
// [][]float32 slice with a nil error. The CR requires [][]float32{} (non-nil),
// not a nil slice, so both length and nilness are checked.
func TestEmbedBatch_Nil(t *testing.T) {
	m := getSharedModel(t)
	vecs, err := m.EmbedBatch(nil)
	if err != nil {
		t.Fatalf("EmbedBatch(nil) returned error: %v", err)
	}
	if vecs == nil {
		t.Error("EmbedBatch(nil) returned nil; want non-nil empty [][]float32{}")
	}
	if len(vecs) != 0 {
		t.Errorf("EmbedBatch(nil) len = %d, want 0", len(vecs))
	}
}

// TestEmbedBatch_EmptySlice verifies that EmbedBatch([]string{}) returns a
// non-nil empty [][]float32 slice with a nil error. The CR requires
// [][]float32{} (non-nil), not a nil slice, so both length and nilness are
// checked.
func TestEmbedBatch_EmptySlice(t *testing.T) {
	m := getSharedModel(t)
	vecs, err := m.EmbedBatch([]string{})
	if err != nil {
		t.Fatalf("EmbedBatch([]string{}) returned error: %v", err)
	}
	if vecs == nil {
		t.Error("EmbedBatch([]string{}) returned nil; want non-nil empty [][]float32{}")
	}
	if len(vecs) != 0 {
		t.Errorf("EmbedBatch([]string{}) len = %d, want 0", len(vecs))
	}
}

// TestEmbedBatch_ThreeStrings verifies that EmbedBatch returns exactly three
// length-384 L2-normalized vectors for a three-element input.
func TestEmbedBatch_ThreeStrings(t *testing.T) {
	m := getSharedModel(t)
	vecs, err := m.EmbedBatch([]string{"x", "y", "z"})
	if err != nil {
		t.Fatalf("EmbedBatch() returned error: %v", err)
	}
	if len(vecs) != 3 {
		t.Fatalf("EmbedBatch() len = %d, want 3", len(vecs))
	}
	for i, vec := range vecs {
		if len(vec) != embeddingDim {
			t.Errorf("vecs[%d] len = %d, want %d", i, len(vec), embeddingDim)
			continue
		}
		if norm := l2Norm(vec); math.Abs(norm-1.0) > 1e-5 {
			t.Errorf("vecs[%d] norm = %f, want 1.0 (±1e-5)", i, norm)
		}
	}
}

// TestEmbedBatch_WithEmptyEntry verifies that EmbedBatch(["hello", ""])
// returns two length-384 vectors: a normalized vector for "hello" and an
// all-zero vector for the empty string.
func TestEmbedBatch_WithEmptyEntry(t *testing.T) {
	m := getSharedModel(t)
	vecs, err := m.EmbedBatch([]string{"hello", ""})
	if err != nil {
		t.Fatalf("EmbedBatch() returned error: %v", err)
	}
	if len(vecs) != 2 {
		t.Fatalf("EmbedBatch() len = %d, want 2", len(vecs))
	}

	// vecs[0] ("hello"): length-384, L2-normalized.
	if len(vecs[0]) != embeddingDim {
		t.Errorf(`vecs[0] ("hello") len = %d, want %d`, len(vecs[0]), embeddingDim)
	} else if norm := l2Norm(vecs[0]); math.Abs(norm-1.0) > 1e-5 {
		t.Errorf(`vecs[0] ("hello") norm = %f, want 1.0 (±1e-5)`, norm)
	}

	// vecs[1] (""): length-384, all zeros.
	if len(vecs[1]) != embeddingDim {
		t.Errorf(`vecs[1] ("") len = %d, want %d`, len(vecs[1]), embeddingDim)
	} else if !isAllZeros(vecs[1]) {
		t.Error(`vecs[1] ("") should be all-zero vector`)
	}
}

// TestEmbedBatch_AllEmpty verifies that EmbedBatch with only empty strings
// returns the correct number of all-zero vectors without running inference.
func TestEmbedBatch_AllEmpty(t *testing.T) {
	m := getSharedModel(t)
	vecs, err := m.EmbedBatch([]string{"", "", ""})
	if err != nil {
		t.Fatalf("EmbedBatch() returned error: %v", err)
	}
	if len(vecs) != 3 {
		t.Fatalf("EmbedBatch() len = %d, want 3", len(vecs))
	}
	for i, vec := range vecs {
		if len(vec) != embeddingDim {
			t.Errorf("vecs[%d] len = %d, want %d", i, len(vec), embeddingDim)
			continue
		}
		if !isAllZeros(vec) {
			t.Errorf("vecs[%d] (empty string) should be all-zero vector", i)
		}
	}
}

