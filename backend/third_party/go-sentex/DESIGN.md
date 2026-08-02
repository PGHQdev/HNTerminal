# go-sentex Design

This document describes how `go-sentex` is put together. For the user-facing
quick start, see [README.md](README.md).

## Goals

- Produce sentence embeddings from a Go program with no CGo, no Python,
  and no external system dependencies.
- Ship as a plain `go get` dependency — first-run model download, no
  build-time artifacts.
- Keep the public API small: load, embed, batch, dimensions.

## Dependency stack

Three pure-Go libraries do the heavy lifting. All three were confirmed to
build with `CGO_ENABLED=0` and contain no `import "C"` in non-test files.

| Layer | Package | Role |
|---|---|---|
| Inference engine | [`github.com/gomlx/gomlx`](https://github.com/gomlx/gomlx) + `backends/simplego` | Pure Go ML runtime. The `simplego` backend is a self-contained CPU executor designed for CGo-free environments. |
| ONNX loader | [`github.com/gomlx/onnx-gomlx`](https://github.com/gomlx/onnx-gomlx) | Parses an ONNX protobuf and materializes it as a GoMLX computation graph. |
| Tokenizer | [`github.com/sugarme/tokenizer`](https://github.com/sugarme/tokenizer) | Pure Go port of HuggingFace tokenizers, with WordPiece support for BERT-family models. |

## Repository layout

```
go-sentex/
├── sentex.go          Public API: Model, LoadModel, Embed, EmbedBatch, Dimensions
├── cache.go           HF cache directory resolution (HF_HOME, os.UserCacheDir)
├── download.go        HTTP download, SHA256 verification, atomic rename
├── tokenize.go        sugarme/tokenizer wiring; truncation and batch encoding
├── inference.go       GoMLX executor: parse ONNX, compile graph, run inputs
├── pooling.go         Masked mean pooling and L2 normalization
├── *_test.go          Unit, integration, race, and semantic-similarity tests
├── testdata/          Fixture tokenizer.json and a small ONNX model for tests
├── DESIGN.md          Design overview (this document)
└── README.md          Project overview and quick start guide
```

## Inference pipeline

`Embed` and `EmbedBatch` share the same pipeline; the only difference is
that `EmbedBatch` pads each sequence out to the longest in the batch.

1. **Tokenize** (`tokenize.go`) — WordPiece encode with special tokens,
   producing `input_ids`, `attention_mask`, and `token_type_ids`.
   Truncation is configured on the tokenizer at `maxSeqLen = 256`;
   padding is applied manually in `encodeBatch` so the caller owns the
   flat row-major layout.
2. **Run the model** (`inference.go`) — the ONNX graph is parsed once at
   load time and compiled into a reusable `context.Exec` on the SimpleGo
   backend. Each call reshapes the input int64 slices into tensors of
   shape `[batch, seq_len]`, invokes `exec.Call`, and extracts the last
   hidden state of shape `[batch, seq_len, 384]`.
3. **Mean-pool with mask** (`pooling.go`) — average token embeddings
   across the sequence dimension, weighting each position by its
   attention-mask value so padding tokens do not contribute.
4. **L2 normalize** (`pooling.go`) — scale each row to unit length so
   cosine similarity collapses to a dot product.
5. **Return** — 384-dimensional `[]float32` per input.

Empty strings are short-circuited in `Embed` / `EmbedBatch` to return a
length-384 all-zero vector without invoking the tokenizer or model.

## Concurrency model

The GoMLX executor is not assumed to be goroutine-safe. `Model` holds a
`sync.Mutex` that serializes every call into the executor. Tokenization
and pooling happen outside the lock.

This is the simplest correct option; if a future workload needs higher
concurrency, the mutex can be replaced with a pool of executors without
changing the public API. `race_test.go` exercises concurrent callers to
guard against regressions.

## Model distribution

Weights are not embedded in the binary and not committed to the repo:

- `go:embed` requires the file at build time; gitignoring would break
  `go install`.
- GitHub hard-blocks files over 100 MB; the model is 86 MB.
- Git LFS requires an extra plugin on the consumer side.
- Requiring `huggingface-cli` (Python) would defeat the point of a pure
  Go tool.

Instead, `LoadModel` resolves a cache directory and downloads any missing
files over plain `net/http` on first use.

### Cache directory resolution (`cache.go`)

```
if HF_HOME is set:
    root = $HF_HOME
else:
    root = os.UserCacheDir() + "/huggingface"

modelDir = root + "/hub/models--sentence-transformers--all-MiniLM-L6-v2"
modelFile       = modelDir + "/model.onnx"
tokenizerFile   = modelDir + "/tokenizer.json"
```

This matches the layout used by Python's `huggingface_hub`, so users who
have already pulled the model in Python avoid a duplicate download.

### Download protocol (`download.go`)

For each required file:

1. If the final path already exists, use it. No HEAD request, no
   staleness check — the cache is content-addressed by model repo.
2. Otherwise, stream the HTTP body to a unique temp file
   (`model.onnx.tmp.<pid>`) in the same directory. Progress is written
   to `os.Stderr`.
3. Verify SHA256 against a compiled-in expected digest (`modelSHA256`,
   `tokenizerSHA256` in `sentex.go`). On mismatch, delete the temp file
   and return an error.
4. `os.Rename` the temp file to the final path. POSIX guarantees the
   rename is atomic within a filesystem, so concurrent downloads
   converge on one correct file; the loser's rename simply overwrites
   an identical byte sequence.

Worst case under a simultaneous cold start: duplicated bandwidth. No
file locking, no corruption.

## Error handling

Every public entry point returns an error rather than panicking.
`LoadModel` wraps failures from path resolution, download/verification,
tokenizer parse, and ONNX parse so the caller can tell which stage
failed. `Embed` / `EmbedBatch` wrap tokenizer and inference errors the
same way.

## Test strategy

- `cache_test.go` — HF_HOME override, fallback to `os.UserCacheDir`,
  path composition.
- `download_test.go` — happy path, checksum mismatch, atomic rename,
  concurrent downloads against an `httptest.Server`.
- `tokenize_test.go` — known inputs and their expected ids/mask/type_ids
  (including truncation behavior at 256 tokens).
- `inference_test.go` — loading and running a small fixture ONNX model
  from `testdata/`.
- `pooling_test.go` — mask-weighted mean pooling and L2 normalization
  against hand-computed expected values.
- `model_test.go` — end-to-end against the real model: dimensions,
  determinism (same input → identical output bytes), basic semantic
  similarity (related sentences closer than unrelated ones), empty
  inputs, batch ordering.
- `race_test.go` — runs `Embed` concurrently from many goroutines under
  `-race` to catch any regression in the mutex discipline.

## Non-goals

- GPU or accelerator support. SimpleGo is CPU-only by design.
- Alternate models or quantization. Switching would mean new checksums,
  potentially a different tokenizer, and different output dimensions —
  all of which belong in a fork or a follow-up package rather than
  behind a flag.
- Streaming, tokenization-only, or pooling-only public APIs. The
  library's contract is "string in, embedding out."

## Deferred decisions

- If the SimpleGo backend later exposes a thread-safe run mode, the
  `sync.Mutex` in `Model` can be removed without a public API change.
- If users need a way to pre-warm the cache (e.g. Docker image bake),
  a small `Download()` helper that exposes `ensureFile` behavior without
  loading the model can be added later without breaking existing
  callers.
