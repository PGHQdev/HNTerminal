// Package sentex provides pure-Go sentence embeddings via the all-MiniLM-L6-v2
// transformer model. Zero CGo, zero external system dependencies.
package sentex

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/sugarme/tokenizer"
)

// URLs and expected SHA256 digests for the model files hosted on HuggingFace Hub.
const (
	modelURL    = "https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main/onnx/model.onnx"
	tokenizerURL = "https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main/tokenizer.json"

	modelSHA256     = "6fd5d72fe4589f189f8ebc006442dbb529bb7ce38f8082112682524616046452"
	tokenizerSHA256 = "be50c3628f2bf5bb5e3a7f17b1f74611b2561a3a27eeab05e5aa30f411572037"
)

// embeddingDim is the output dimensionality for all-MiniLM-L6-v2.
const embeddingDim = 384

// Model holds the loaded sentence-embedding model. The internal fields are
// unexported; callers interact exclusively through the public methods.
type Model struct {
	tk *tokenizer.Tokenizer
	om *onnxModel
	mu sync.Mutex
}

// LoadModel returns a ready-to-use Model. On first call the model weights are
// downloaded to the local HuggingFace Hub cache if they are not already present.
// Progress lines are written to os.Stderr during download; no output once warm.
func LoadModel() (*Model, error) {
	modelPath, err := modelFilePath()
	if err != nil {
		return nil, fmt.Errorf("LoadModel: resolve model path: %w", err)
	}
	tokenizerPath, err := tokenizerFilePath()
	if err != nil {
		return nil, fmt.Errorf("LoadModel: resolve tokenizer path: %w", err)
	}

	ctx := context.Background()
	if err := ensureFile(ctx, modelURL, modelPath, modelSHA256, os.Stderr); err != nil {
		return nil, fmt.Errorf("LoadModel: ensure model file: %w", err)
	}
	if err := ensureFile(ctx, tokenizerURL, tokenizerPath, tokenizerSHA256, os.Stderr); err != nil {
		return nil, fmt.Errorf("LoadModel: ensure tokenizer file: %w", err)
	}

	tk, err := loadTokenizer(tokenizerPath)
	if err != nil {
		return nil, fmt.Errorf("LoadModel: load tokenizer: %w", err)
	}

	om, err := loadONNXModel(modelPath)
	if err != nil {
		return nil, fmt.Errorf("LoadModel: load ONNX model: %w", err)
	}

	return &Model{tk: tk, om: om}, nil
}

// Dimensions returns the length of every embedding vector produced by this model.
// For all-MiniLM-L6-v2 that is always 384.
func (m *Model) Dimensions() int {
	return embeddingDim
}

// Embed returns a 384-dimensional unit-norm embedding for the given text.
// An empty string returns a length-384 all-zero vector with a nil error.
func (m *Model) Embed(text string) ([]float32, error) {
	if text == "" {
		return make([]float32, embeddingDim), nil
	}

	ids, mask, typeIds, err := encodeText(m.tk, text)
	if err != nil {
		return nil, fmt.Errorf("Embed: tokenize: %w", err)
	}
	seqLen := len(ids)

	m.mu.Lock()
	hidden, dim, err := runONNX(m.om, ids, mask, typeIds, 1, seqLen)
	m.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("Embed: inference: %w", err)
	}

	pooled := meanPool(hidden, mask, 1, seqLen, dim)
	l2Normalize(pooled, 1, dim)
	return pooled, nil
}

// EmbedBatch returns one embedding per element of texts, in the same order.
// Empty strings yield all-zero length-384 vectors; non-empty entries yield
// L2-normalized length-384 vectors. A nil or empty slice returns [][]float32{}
// with a nil error.
func (m *Model) EmbedBatch(texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}

	// Pre-allocate result; fill zero vectors for empty slots immediately.
	result := make([][]float32, len(texts))

	var nonEmptyIdx []int
	var nonEmptyTexts []string
	for i, text := range texts {
		if text == "" {
			result[i] = make([]float32, embeddingDim)
		} else {
			nonEmptyIdx = append(nonEmptyIdx, i)
			nonEmptyTexts = append(nonEmptyTexts, text)
		}
	}

	if len(nonEmptyTexts) == 0 {
		return result, nil
	}

	ids, mask, typeIds, seqLen, err := encodeBatch(m.tk, nonEmptyTexts)
	if err != nil {
		return nil, fmt.Errorf("EmbedBatch: tokenize: %w", err)
	}

	batch := len(nonEmptyTexts)
	m.mu.Lock()
	hidden, dim, err := runONNX(m.om, ids, mask, typeIds, batch, seqLen)
	m.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("EmbedBatch: inference: %w", err)
	}

	pooled := meanPool(hidden, mask, batch, seqLen, dim)
	l2Normalize(pooled, batch, dim)

	for batchIdx, origIdx := range nonEmptyIdx {
		vec := make([]float32, dim)
		copy(vec, pooled[batchIdx*dim:(batchIdx+1)*dim])
		result[origIdx] = vec
	}

	return result, nil
}
