package sentex

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// modelRepo is the expected HuggingFace Hub repository directory name for
// sentence-transformers/all-MiniLM-L6-v2. Defined here so every test case
// references a single source of truth rather than copy-pasting a long string.
const modelRepo = "models--sentence-transformers--all-MiniLM-L6-v2"

// ----------------------------------------------------------------------------
// hfCacheRoot
// ----------------------------------------------------------------------------

// TestHFCacheRoot_HFHomeSetNonEmpty verifies that hfCacheRoot returns the
// HF_HOME value verbatim when the variable is set to a non-empty string.
func TestHFCacheRoot_HFHomeSetNonEmpty(t *testing.T) {
	t.Setenv("HF_HOME", "/tmp/hf_home_test")

	got, err := hfCacheRoot()
	if err != nil {
		t.Fatalf("hfCacheRoot() error = %v; want nil", err)
	}
	if got != "/tmp/hf_home_test" {
		t.Errorf("hfCacheRoot() = %q; want %q", got, "/tmp/hf_home_test")
	}
}

// TestHFCacheRoot_HFHomeEmpty verifies that hfCacheRoot falls back to
// filepath.Join(os.UserCacheDir(), "huggingface") when HF_HOME is set to an
// empty string (treated the same as unset per CR-02).
func TestHFCacheRoot_HFHomeEmpty(t *testing.T) {
	t.Setenv("HF_HOME", "")

	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		t.Skipf("os.UserCacheDir() unavailable on this platform: %v", err)
	}
	want := filepath.Join(userCacheDir, "huggingface")

	got, err := hfCacheRoot()
	if err != nil {
		t.Fatalf("hfCacheRoot() error = %v; want nil", err)
	}
	if got != want {
		t.Errorf("hfCacheRoot() = %q; want %q", got, want)
	}
}

// TestHFCacheRoot_HFHomeUnset verifies that hfCacheRoot falls back to
// filepath.Join(os.UserCacheDir(), "huggingface") when HF_HOME is not set at
// all in the environment.
func TestHFCacheRoot_HFHomeUnset(t *testing.T) {
	// Save and remove HF_HOME so it is truly absent for this test.
	if orig, ok := os.LookupEnv("HF_HOME"); ok {
		t.Cleanup(func() { os.Setenv("HF_HOME", orig) })
	} else {
		t.Cleanup(func() { os.Unsetenv("HF_HOME") })
	}
	os.Unsetenv("HF_HOME")

	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		t.Skipf("os.UserCacheDir() unavailable on this platform: %v", err)
	}
	want := filepath.Join(userCacheDir, "huggingface")

	got, err := hfCacheRoot()
	if err != nil {
		t.Fatalf("hfCacheRoot() error = %v; want nil", err)
	}
	if got != want {
		t.Errorf("hfCacheRoot() = %q; want %q", got, want)
	}
}

// TestHFCacheRoot_FallbackStartsWithUserCacheDir verifies that when HF_HOME is
// unset the returned path has os.UserCacheDir() as its prefix.
func TestHFCacheRoot_FallbackStartsWithUserCacheDir(t *testing.T) {
	t.Setenv("HF_HOME", "")

	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		t.Skipf("os.UserCacheDir() unavailable on this platform: %v", err)
	}

	got, err := hfCacheRoot()
	if err != nil {
		t.Fatalf("hfCacheRoot() error = %v; want nil", err)
	}
	if !strings.HasPrefix(got, userCacheDir) {
		t.Errorf("hfCacheRoot() = %q; want path starting with %q", got, userCacheDir)
	}
}

// TestHFCacheRoot_VerbatimWithTrailingSlash verifies that HF_HOME values with
// trailing path separators are returned verbatim (no stripping by hfCacheRoot).
func TestHFCacheRoot_VerbatimWithTrailingSlash(t *testing.T) {
	t.Setenv("HF_HOME", "/tmp/custom_hf/")

	got, err := hfCacheRoot()
	if err != nil {
		t.Fatalf("hfCacheRoot() error = %v; want nil", err)
	}
	if got != "/tmp/custom_hf/" {
		t.Errorf("hfCacheRoot() = %q; want %q (verbatim)", got, "/tmp/custom_hf/")
	}
}

// TestHFCacheRoot_PropagatesUserCacheDirError verifies that hfCacheRoot returns
// a non-nil error when HF_HOME is unset and os.UserCacheDir() itself fails.
// CR-02 specifies: "If HF_HOME is unset and os.UserCacheDir() returns an
// error, propagate the error."
func TestHFCacheRoot_PropagatesUserCacheDirError(t *testing.T) {
	// Force os.UserCacheDir() to fail by zeroing out every env var it consults.
	// The exact variable(s) depend on GOOS; t.Setenv restores them after the test.
	switch runtime.GOOS {
	case "windows":
		t.Setenv("LocalAppData", "")
	case "darwin", "ios":
		t.Setenv("HOME", "")
	case "plan9":
		t.Setenv("home", "")
	default: // Linux and other Unix variants
		t.Setenv("XDG_CACHE_HOME", "")
		t.Setenv("HOME", "")
	}
	// HF_HOME must be absent (empty) so the fallback path is taken.
	t.Setenv("HF_HOME", "")

	_, err := hfCacheRoot()
	if err == nil {
		t.Error("hfCacheRoot() error = nil; want non-nil error when os.UserCacheDir() fails")
	}
}

// ----------------------------------------------------------------------------
// modelCacheDir
// ----------------------------------------------------------------------------

// TestModelCacheDir_WithHFHome verifies that modelCacheDir returns the
// expected subdirectory under a custom HF_HOME.
func TestModelCacheDir_WithHFHome(t *testing.T) {
	t.Setenv("HF_HOME", "/tmp/foo")

	want := filepath.Join("/tmp/foo", "hub", modelRepo)

	got, err := modelCacheDir()
	if err != nil {
		t.Fatalf("modelCacheDir() error = %v; want nil", err)
	}
	if got != want {
		t.Errorf("modelCacheDir() = %q; want %q", got, want)
	}
}

// TestModelCacheDir_WithoutHFHome verifies that modelCacheDir returns a path
// rooted under os.UserCacheDir() that contains the expected hub and repo
// segments when HF_HOME is unset.
func TestModelCacheDir_WithoutHFHome(t *testing.T) {
	t.Setenv("HF_HOME", "")

	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		t.Skipf("os.UserCacheDir() unavailable on this platform: %v", err)
	}
	want := filepath.Join(userCacheDir, "huggingface", "hub", modelRepo)

	got, err := modelCacheDir()
	if err != nil {
		t.Fatalf("modelCacheDir() error = %v; want nil", err)
	}
	if got != want {
		t.Errorf("modelCacheDir() = %q; want %q", got, want)
	}
}

// TestModelCacheDir_ContainsModelRepo verifies that the modelCacheDir result
// always ends with the expected repository directory name regardless of
// HF_HOME value.
func TestModelCacheDir_ContainsModelRepo(t *testing.T) {
	tests := []struct {
		name   string
		hfHome string
	}{
		{"with HF_HOME", "/tmp/bar"},
		{"without HF_HOME", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HF_HOME", tt.hfHome)
			if tt.hfHome == "" {
				if _, err := os.UserCacheDir(); err != nil {
					t.Skipf("os.UserCacheDir() unavailable: %v", err)
				}
			}

			got, err := modelCacheDir()
			if err != nil {
				t.Fatalf("modelCacheDir() error = %v; want nil", err)
			}
			if filepath.Base(got) != modelRepo {
				t.Errorf("modelCacheDir() base = %q; want %q", filepath.Base(got), modelRepo)
			}
		})
	}
}

// TestModelCacheDir_HubSegmentPresent verifies that "hub" appears as a path
// segment in the modelCacheDir result (between the HF root and the model repo).
func TestModelCacheDir_HubSegmentPresent(t *testing.T) {
	t.Setenv("HF_HOME", "/tmp/foo")

	got, err := modelCacheDir()
	if err != nil {
		t.Fatalf("modelCacheDir() error = %v; want nil", err)
	}

	// Expect .../hub/models--sentence-transformers--all-MiniLM-L6-v2
	parent := filepath.Dir(got)
	if filepath.Base(parent) != "hub" {
		t.Errorf("modelCacheDir() parent dir = %q; want %q", filepath.Base(parent), "hub")
	}
}

// ----------------------------------------------------------------------------
// modelFilePath
// ----------------------------------------------------------------------------

// TestModelFilePath_WithHFHome is the primary acceptance-criteria test from
// CR-02: with HF_HOME=/tmp/foo, modelFilePath must return exactly
// /tmp/foo/hub/models--sentence-transformers--all-MiniLM-L6-v2/model.onnx
// (using filepath.Join for platform-native separators).
func TestModelFilePath_WithHFHome(t *testing.T) {
	t.Setenv("HF_HOME", "/tmp/foo")

	want := filepath.Join("/tmp/foo", "hub", modelRepo, "model.onnx")

	got, err := modelFilePath()
	if err != nil {
		t.Fatalf("modelFilePath() error = %v; want nil", err)
	}
	if got != want {
		t.Errorf("modelFilePath() = %q; want %q", got, want)
	}
}

// TestModelFilePath_WithoutHFHome verifies that modelFilePath returns a path
// rooted under os.UserCacheDir() when HF_HOME is unset.
func TestModelFilePath_WithoutHFHome(t *testing.T) {
	t.Setenv("HF_HOME", "")

	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		t.Skipf("os.UserCacheDir() unavailable on this platform: %v", err)
	}
	want := filepath.Join(userCacheDir, "huggingface", "hub", modelRepo, "model.onnx")

	got, err := modelFilePath()
	if err != nil {
		t.Fatalf("modelFilePath() error = %v; want nil", err)
	}
	if got != want {
		t.Errorf("modelFilePath() = %q; want %q", got, want)
	}
}

// TestModelFilePath_EndsWithModelOnnx verifies that modelFilePath always
// returns a path whose base name is "model.onnx".
func TestModelFilePath_EndsWithModelOnnx(t *testing.T) {
	t.Setenv("HF_HOME", "/tmp/baz")

	got, err := modelFilePath()
	if err != nil {
		t.Fatalf("modelFilePath() error = %v; want nil", err)
	}
	if filepath.Base(got) != "model.onnx" {
		t.Errorf("modelFilePath() base = %q; want %q", filepath.Base(got), "model.onnx")
	}
}

// TestModelFilePath_StartsWithUserCacheDir verifies that when HF_HOME is
// absent the returned path begins with os.UserCacheDir() — acceptance criteria
// from CR-02.
func TestModelFilePath_StartsWithUserCacheDir(t *testing.T) {
	t.Setenv("HF_HOME", "")

	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		t.Skipf("os.UserCacheDir() unavailable on this platform: %v", err)
	}

	got, err := modelFilePath()
	if err != nil {
		t.Fatalf("modelFilePath() error = %v; want nil", err)
	}
	if !strings.HasPrefix(got, userCacheDir) {
		t.Errorf("modelFilePath() = %q; want path starting with %q", got, userCacheDir)
	}
}

// ----------------------------------------------------------------------------
// tokenizerFilePath
// ----------------------------------------------------------------------------

// TestTokenizerFilePath_WithHFHome verifies that tokenizerFilePath returns the
// expected path under a custom HF_HOME.
func TestTokenizerFilePath_WithHFHome(t *testing.T) {
	t.Setenv("HF_HOME", "/tmp/foo")

	want := filepath.Join("/tmp/foo", "hub", modelRepo, "tokenizer.json")

	got, err := tokenizerFilePath()
	if err != nil {
		t.Fatalf("tokenizerFilePath() error = %v; want nil", err)
	}
	if got != want {
		t.Errorf("tokenizerFilePath() = %q; want %q", got, want)
	}
}

// TestTokenizerFilePath_EndsSuffix is the acceptance-criteria test from CR-02:
// tokenizerFilePath must end in
// .../models--sentence-transformers--all-MiniLM-L6-v2/tokenizer.json.
func TestTokenizerFilePath_EndsSuffix(t *testing.T) {
	t.Setenv("HF_HOME", "/tmp/foo")

	wantSuffix := filepath.Join(modelRepo, "tokenizer.json")

	got, err := tokenizerFilePath()
	if err != nil {
		t.Fatalf("tokenizerFilePath() error = %v; want nil", err)
	}
	if !strings.HasSuffix(got, wantSuffix) {
		t.Errorf("tokenizerFilePath() = %q; want suffix %q", got, wantSuffix)
	}
}

// TestTokenizerFilePath_WithoutHFHome verifies that tokenizerFilePath returns
// the correct path under os.UserCacheDir() when HF_HOME is unset.
func TestTokenizerFilePath_WithoutHFHome(t *testing.T) {
	t.Setenv("HF_HOME", "")

	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		t.Skipf("os.UserCacheDir() unavailable on this platform: %v", err)
	}
	want := filepath.Join(userCacheDir, "huggingface", "hub", modelRepo, "tokenizer.json")

	got, err := tokenizerFilePath()
	if err != nil {
		t.Fatalf("tokenizerFilePath() error = %v; want nil", err)
	}
	if got != want {
		t.Errorf("tokenizerFilePath() = %q; want %q", got, want)
	}
}

// TestTokenizerFilePath_EndsWithTokenizerJSON verifies that tokenizerFilePath
// always returns a path whose base name is "tokenizer.json".
func TestTokenizerFilePath_EndsWithTokenizerJSON(t *testing.T) {
	t.Setenv("HF_HOME", "/tmp/baz")

	got, err := tokenizerFilePath()
	if err != nil {
		t.Fatalf("tokenizerFilePath() error = %v; want nil", err)
	}
	if filepath.Base(got) != "tokenizer.json" {
		t.Errorf("tokenizerFilePath() base = %q; want %q", filepath.Base(got), "tokenizer.json")
	}
}

// ----------------------------------------------------------------------------
// No filesystem side effects
// ----------------------------------------------------------------------------

// TestNoFilesystemSideEffects verifies that calling any of the cache-path
// helpers does not create files or directories on disk — the helpers are pure
// path-construction functions with no I/O.
func TestNoFilesystemSideEffects(t *testing.T) {
	// Use a path that is guaranteed not to exist.
	sentinel := filepath.Join(t.TempDir(), "hf_sentinel_should_not_be_created")
	t.Setenv("HF_HOME", sentinel)

	helpers := []struct {
		name string
		fn   func() (string, error)
	}{
		{"hfCacheRoot", hfCacheRoot},
		{"modelCacheDir", modelCacheDir},
		{"modelFilePath", modelFilePath},
		{"tokenizerFilePath", tokenizerFilePath},
	}

	for _, h := range helpers {
		t.Run(h.name, func(t *testing.T) {
			_, err := h.fn()
			if err != nil {
				t.Fatalf("%s() error = %v; want nil", h.name, err)
			}
			// The sentinel directory itself must not have been created.
			if _, statErr := os.Stat(sentinel); !os.IsNotExist(statErr) {
				t.Errorf("%s() created directory %q; helpers must not touch the filesystem", h.name, sentinel)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// Determinism
// ----------------------------------------------------------------------------

// TestPathsDeterminism verifies that repeated calls to each helper within the
// same test return identical paths (no hidden mutable state).
func TestPathsDeterminism(t *testing.T) {
	t.Setenv("HF_HOME", "/tmp/determinism_test")

	helpers := []struct {
		name string
		fn   func() (string, error)
	}{
		{"hfCacheRoot", hfCacheRoot},
		{"modelCacheDir", modelCacheDir},
		{"modelFilePath", modelFilePath},
		{"tokenizerFilePath", tokenizerFilePath},
	}

	for _, h := range helpers {
		t.Run(h.name, func(t *testing.T) {
			first, err := h.fn()
			if err != nil {
				t.Fatalf("%s() first call error = %v; want nil", h.name, err)
			}
			second, err := h.fn()
			if err != nil {
				t.Fatalf("%s() second call error = %v; want nil", h.name, err)
			}
			if first != second {
				t.Errorf("%s() first = %q, second = %q; want identical results", h.name, first, second)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// filepath.Join consistency — model/tokenizer paths share the same parent dir
// ----------------------------------------------------------------------------

// TestModelAndTokenizerShareParentDir verifies that modelFilePath and
// tokenizerFilePath both resolve to the same parent directory, confirming they
// are siblings inside modelCacheDir.
func TestModelAndTokenizerShareParentDir(t *testing.T) {
	t.Setenv("HF_HOME", "/tmp/foo")

	cacheDir, err := modelCacheDir()
	if err != nil {
		t.Fatalf("modelCacheDir() error = %v; want nil", err)
	}
	modelPath, err := modelFilePath()
	if err != nil {
		t.Fatalf("modelFilePath() error = %v; want nil", err)
	}
	tokenizerPath, err := tokenizerFilePath()
	if err != nil {
		t.Fatalf("tokenizerFilePath() error = %v; want nil", err)
	}

	if filepath.Dir(modelPath) != cacheDir {
		t.Errorf("modelFilePath() parent = %q; want modelCacheDir() = %q", filepath.Dir(modelPath), cacheDir)
	}
	if filepath.Dir(tokenizerPath) != cacheDir {
		t.Errorf("tokenizerFilePath() parent = %q; want modelCacheDir() = %q", filepath.Dir(tokenizerPath), cacheDir)
	}
}
