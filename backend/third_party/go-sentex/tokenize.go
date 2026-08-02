package sentex

import (
	"github.com/sugarme/tokenizer"
	"github.com/sugarme/tokenizer/pretrained"
)

// maxSeqLen is the maximum number of tokens (including [CLS] and [SEP]) that
// the tokenizer will produce. Sequences longer than this are truncated.
const maxSeqLen = 256

// loadTokenizer opens the tokenizer.json at path and returns a configured
// *tokenizer.Tokenizer ready for inference. Truncation is set to maxSeqLen;
// padding is disabled (callers that need padding — i.e. encodeBatch — apply
// it manually so they can control the flat row-major output layout).
func loadTokenizer(path string) (*tokenizer.Tokenizer, error) {
	tk, err := pretrained.FromFile(path)
	if err != nil {
		return nil, err
	}
	tk.WithTruncation(&tokenizer.TruncationParams{
		MaxLength: maxSeqLen,
		Strategy:  tokenizer.LongestFirst,
		Stride:    0,
	})
	tk.WithPadding(nil)
	return tk, nil
}

// encodeText encodes a single string with special tokens ([CLS] and [SEP]).
// The returned slices are all of equal length and contain no padding; every
// mask value is 1. For an empty string the output is [CLS, SEP] (length 2).
func encodeText(tk *tokenizer.Tokenizer, text string) (ids, mask, typeIds []int64, err error) {
	enc, err := tk.EncodeSingle(text, true)
	if err != nil {
		return nil, nil, nil, err
	}
	rawIds := enc.GetIds()
	rawMask := enc.GetAttentionMask()
	rawTypeIds := enc.GetTypeIds()
	n := len(rawIds)
	ids = make([]int64, n)
	mask = make([]int64, n)
	typeIds = make([]int64, n)
	for i := 0; i < n; i++ {
		ids[i] = int64(rawIds[i])
		mask[i] = int64(rawMask[i])
		typeIds[i] = int64(rawTypeIds[i])
	}
	return ids, mask, typeIds, nil
}

// encodeBatch encodes a slice of strings into flat row-major int64 tensors
// suitable for batched ONNX inference.
//
// seqLen is the length of the longest encoded row (never greater than
// maxSeqLen). All three output slices have length len(texts)*seqLen.
// Shorter rows are right-padded: ids padded with 0 ([PAD]), mask with 0,
// typeIds with 0. token_type_ids is all zeros (single-sentence inputs).
//
// A nil or empty texts slice returns empty slices and seqLen == 0 with no
// error.
func encodeBatch(tk *tokenizer.Tokenizer, texts []string) (ids, mask, typeIds []int64, seqLen int, err error) {
	if len(texts) == 0 {
		return nil, nil, nil, 0, nil
	}

	type row struct {
		ids     []int64
		mask    []int64
		typeIds []int64
	}
	rows := make([]row, len(texts))
	for i, text := range texts {
		rIds, rMask, rTypeIds, encErr := encodeText(tk, text)
		if encErr != nil {
			return nil, nil, nil, 0, encErr
		}
		rows[i] = row{rIds, rMask, rTypeIds}
		if len(rIds) > seqLen {
			seqLen = len(rIds)
		}
	}

	total := len(texts) * seqLen
	ids = make([]int64, total)
	mask = make([]int64, total)
	typeIds = make([]int64, total)

	for i, r := range rows {
		base := i * seqLen
		copy(ids[base:], r.ids)
		copy(mask[base:], r.mask)
		// typeIds[base:] stays zero — single-sentence input convention
		// padding positions in ids and mask remain 0 (zero initialised)
	}

	return ids, mask, typeIds, seqLen, nil
}
