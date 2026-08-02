package sentex

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

// modelONNXURL is the HuggingFace Hub download URL for the all-MiniLM-L6-v2
// ONNX model file used in integration tests.
const modelONNXURL = "https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main/onnx/model.onnx"

// inferenceTestDim is the expected hidden-state vector dimension for
// all-MiniLM-L6-v2: 384 floats per token position.
const inferenceTestDim = 384

// inferenceTestBatch and inferenceTestSeqLen are the fixed input dimensions
// used throughout the forward-pass tests.
const (
	inferenceTestBatch  = 1
	inferenceTestSeqLen = 4
)

// helloWorld* hold the token sequence for "[CLS] hello world [SEP]" in the
// bert-base-uncased vocabulary (IDs are fixed by the BERT vocabulary spec).
//
//	101  = [CLS]
//	7592 = hello
//	2088 = world
//	102  = [SEP]
var (
	helloWorldIDs     = []int64{101, 7592, 2088, 102}
	helloWorldMask    = []int64{1, 1, 1, 1}
	helloWorldTypeIDs = []int64{0, 0, 0, 0}
)

// Package-level model cache so the 86 MB ONNX file is loaded at most once per
// test binary invocation.
var (
	inferenceOnce    sync.Once
	inferenceModel   *onnxModel
	inferenceSkipMsg string
)

// requireONNXModel ensures the real model.onnx is present in the HF cache
// (downloading via ensureFile if absent) and returns a loaded *onnxModel.
// The test is skipped — not failed — when the model cannot be fetched or
// loaded due to environmental reasons (offline machine, no cache dir, etc.).
func requireONNXModel(t *testing.T) *onnxModel {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping ONNX integration test in short mode")
	}
	inferenceOnce.Do(func() {
		path, err := modelFilePath()
		if err != nil {
			inferenceSkipMsg = "modelFilePath: " + err.Error()
			return
		}
		ctx := context.Background()
		if err := ensureFile(ctx, modelONNXURL, path, "", nil); err != nil {
			inferenceSkipMsg = "model.onnx unavailable (offline?): " + err.Error()
			return
		}
		m, err := loadONNXModel(path)
		if err != nil {
			inferenceSkipMsg = "loadONNXModel: " + err.Error()
			return
		}
		inferenceModel = m
	})
	if inferenceSkipMsg != "" {
		t.Skip(inferenceSkipMsg)
	}
	return inferenceModel
}

// ----------------------------------------------------------------------------
// loadONNXModel
// ----------------------------------------------------------------------------

// TestLoadONNXModel_LoadsRealModel verifies that loadONNXModel succeeds when
// given the path to the real all-MiniLM-L6-v2 ONNX file from the HF cache.
// The file is fetched via ensureFile if it is not already present locally.
// The test is skipped rather than failed when the network is unavailable.
func TestLoadONNXModel_LoadsRealModel(t *testing.T) {
	m := requireONNXModel(t)
	if m == nil {
		t.Fatal("requireONNXModel returned nil model without triggering a skip")
	}
}

// TestLoadONNXModel_MalformedBytes_ReturnsError verifies that loadONNXModel
// returns an error (and does not panic) when given a file whose bytes are not
// a valid ONNX protobuf. This test requires no network access.
func TestLoadONNXModel_MalformedBytes_ReturnsError(t *testing.T) {
	garbage := []byte("not a valid protobuf / ONNX model\x00\xff\xfe\xfd\xfe\xff")
	badPath := filepath.Join(t.TempDir(), "bad-model.onnx")
	if err := os.WriteFile(badPath, garbage, 0o644); err != nil {
		t.Fatalf("os.WriteFile: %v", err)
	}

	_, err := loadONNXModel(badPath)
	if err == nil {
		t.Error("loadONNXModel with malformed bytes: expected an error, got nil")
	}
}

// ----------------------------------------------------------------------------
// runONNX — output shape
// ----------------------------------------------------------------------------

// TestRunONNX_HelloWorld_OutputShape verifies that a single forward pass with
// batch=1, seqLen=4 and the "[CLS] hello world [SEP]" token sequence returns:
//   - len(hidden) == batch * seqLen * 384
//   - dim == 384
func TestRunONNX_HelloWorld_OutputShape(t *testing.T) {
	m := requireONNXModel(t)

	hidden, dim, err := runONNX(m,
		helloWorldIDs, helloWorldMask, helloWorldTypeIDs,
		inferenceTestBatch, inferenceTestSeqLen)
	if err != nil {
		t.Fatalf("runONNX: %v", err)
	}

	wantLen := inferenceTestBatch * inferenceTestSeqLen * inferenceTestDim
	if len(hidden) != wantLen {
		t.Errorf("len(hidden) = %d, want %d  (batch=%d seqLen=%d dim=%d)",
			len(hidden), wantLen,
			inferenceTestBatch, inferenceTestSeqLen, inferenceTestDim)
	}
	if dim != inferenceTestDim {
		t.Errorf("dim = %d, want %d", dim, inferenceTestDim)
	}
}

// ----------------------------------------------------------------------------
// runONNX — determinism
// ----------------------------------------------------------------------------

// TestRunONNX_Deterministic verifies that two runONNX calls with byte-identical
// inputs return identical hidden slices. The inference engine must be purely
// functional with no non-deterministic state.
func TestRunONNX_Deterministic(t *testing.T) {
	m := requireONNXModel(t)

	hidden1, _, err := runONNX(m,
		helloWorldIDs, helloWorldMask, helloWorldTypeIDs,
		inferenceTestBatch, inferenceTestSeqLen)
	if err != nil {
		t.Fatalf("first runONNX call: %v", err)
	}

	hidden2, _, err := runONNX(m,
		helloWorldIDs, helloWorldMask, helloWorldTypeIDs,
		inferenceTestBatch, inferenceTestSeqLen)
	if err != nil {
		t.Fatalf("second runONNX call: %v", err)
	}

	if !slices.Equal(hidden1, hidden2) {
		t.Error("runONNX is not deterministic: identical inputs produced different hidden slices")
	}
}

// ----------------------------------------------------------------------------
// runONNX — input sensitivity
// ----------------------------------------------------------------------------

// TestRunONNX_VaryingInput_OutputChanges verifies that the model produces
// different last-hidden-state tensors for different input token sequences,
// confirming that the output is not constant or zero.
func TestRunONNX_VaryingInput_OutputChanges(t *testing.T) {
	m := requireONNXModel(t)

	// Input A: [CLS] hello world [SEP]
	hiddenA, _, err := runONNX(m,
		helloWorldIDs, helloWorldMask, helloWorldTypeIDs,
		inferenceTestBatch, inferenceTestSeqLen)
	if err != nil {
		t.Fatalf("runONNX (input A): %v", err)
	}

	// Input B: [CLS] the cat [SEP]  — completely different token ids
	//   101  = [CLS]
	//   1996 = the
	//   4937 = cat
	//   102  = [SEP]
	idsB := []int64{101, 1996, 4937, 102}
	maskB := []int64{1, 1, 1, 1}
	typeIdsB := []int64{0, 0, 0, 0}

	hiddenB, _, err := runONNX(m,
		idsB, maskB, typeIdsB,
		inferenceTestBatch, inferenceTestSeqLen)
	if err != nil {
		t.Fatalf("runONNX (input B): %v", err)
	}

	if slices.Equal(hiddenA, hiddenB) {
		t.Error("runONNX produced identical hidden states for different inputs; " +
			"model output appears constant or zero across all token ids")
	}
}
