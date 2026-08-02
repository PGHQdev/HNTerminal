package sentex

import (
	"strings"
	"testing"
)

// testTokenizerPath is the path to the committed tokenizer.json used across
// all tokenizer tests. The file is committed under testdata/ per CR-04.
const testTokenizerPath = "testdata/tokenizer.json"

// clsTokenID, sepTokenID, and padTokenID are the special-token IDs for the
// bert-base-uncased vocabulary used by all-MiniLM-L6-v2. These are fixed by
// the BERT vocabulary specification and will not change with minor updates.
const (
	clsTokenID = int64(101)
	sepTokenID = int64(102)
	padTokenID = int64(0) // [PAD] is always token 0 in the BERT vocabulary
)

// tokMaxSeqLen is the configured truncation limit defined in CR-04.
const tokMaxSeqLen = 256

// ----------------------------------------------------------------------------
// Local helpers
// ----------------------------------------------------------------------------

// allZeroInt64 returns true when every element of s is zero.
func allZeroInt64(s []int64) bool {
	for _, v := range s {
		if v != 0 {
			return false
		}
	}
	return true
}

// allOneInt64 returns true when every element of s equals 1.
func allOneInt64(s []int64) bool {
	for _, v := range s {
		if v != 1 {
			return false
		}
	}
	return true
}

// generate400WordText returns a string of 400 space-separated copies of "the".
// "the" is a single-token word in the bert-base-uncased vocabulary, so this
// string reliably produces far more than 256 tokens and exercises truncation.
func generate400WordText() string {
	words := make([]string, 400)
	for i := range words {
		words[i] = "the"
	}
	return strings.Join(words, " ")
}

// ----------------------------------------------------------------------------
// loadTokenizer
// ----------------------------------------------------------------------------

// TestLoadTokenizer_Success is the primary acceptance-criteria test from CR-04:
// loadTokenizer("testdata/tokenizer.json") must succeed — returning a non-nil
// tokenizer and a nil error.
func TestLoadTokenizer_Success(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer(%q) error = %v; want nil", testTokenizerPath, err)
	}
	if tk == nil {
		t.Fatal("loadTokenizer returned nil tokenizer; want non-nil")
	}
}

// TestLoadTokenizer_FileNotFound verifies that loadTokenizer returns a non-nil
// error when the specified path does not exist on disk.
func TestLoadTokenizer_FileNotFound(t *testing.T) {
	_, err := loadTokenizer("testdata/does_not_exist_cr04.json")
	if err == nil {
		t.Fatal("loadTokenizer(nonexistent path) error = nil; want non-nil error")
	}
}

// ----------------------------------------------------------------------------
// encodeText — CLS and SEP placement
// ----------------------------------------------------------------------------

// TestEncodeText_CLSFirst is an acceptance-criteria test: encoding "hello world"
// must produce ids[0] == 101 (CLS), the required first special token for BERT
// input sequences.
func TestEncodeText_CLSFirst(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	ids, _, _, err := encodeText(tk, "hello world")
	if err != nil {
		t.Fatalf(`encodeText("hello world") error = %v; want nil`, err)
	}
	if len(ids) == 0 {
		t.Fatal("encodeText returned empty ids; want at least [CLS] … [SEP]")
	}
	if ids[0] != clsTokenID {
		t.Errorf("ids[0] = %d; want %d (CLS)", ids[0], clsTokenID)
	}
}

// TestEncodeText_SEPLast is an acceptance-criteria test: encoding "hello world"
// must produce ids[last] == 102 (SEP), the required final special token.
func TestEncodeText_SEPLast(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	ids, _, _, err := encodeText(tk, "hello world")
	if err != nil {
		t.Fatalf(`encodeText("hello world") error = %v; want nil`, err)
	}
	if len(ids) == 0 {
		t.Fatal("encodeText returned empty ids; want at least [CLS] … [SEP]")
	}
	if ids[len(ids)-1] != sepTokenID {
		t.Errorf("ids[last] = %d; want %d (SEP)", ids[len(ids)-1], sepTokenID)
	}
}

// ----------------------------------------------------------------------------
// encodeText — equal-length output slices
// ----------------------------------------------------------------------------

// TestEncodeText_EqualLengthSlices verifies that ids, mask, and typeIds returned
// by encodeText always have identical lengths for a non-empty input.
func TestEncodeText_EqualLengthSlices(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	ids, mask, typeIds, err := encodeText(tk, "hello world")
	if err != nil {
		t.Fatalf(`encodeText("hello world") error = %v; want nil`, err)
	}
	if len(ids) != len(mask) {
		t.Errorf("len(ids) = %d, len(mask) = %d; want equal", len(ids), len(mask))
	}
	if len(ids) != len(typeIds) {
		t.Errorf("len(ids) = %d, len(typeIds) = %d; want equal", len(ids), len(typeIds))
	}
}

// ----------------------------------------------------------------------------
// encodeText — mask (single-string path has no padding)
// ----------------------------------------------------------------------------

// TestEncodeText_MaskAllOnes verifies that for the single-string encoding path
// there is no padding, so every mask value must be 1.
func TestEncodeText_MaskAllOnes(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	_, mask, _, err := encodeText(tk, "hello world")
	if err != nil {
		t.Fatalf(`encodeText("hello world") error = %v; want nil`, err)
	}
	if len(mask) == 0 {
		t.Fatal("encodeText returned empty mask")
	}
	if !allOneInt64(mask) {
		t.Errorf("mask = %v; want all 1s (no padding in single-string path)", mask)
	}
}

// ----------------------------------------------------------------------------
// encodeText — token_type_ids
// ----------------------------------------------------------------------------

// TestEncodeText_TokenTypeIdsAllZero verifies that token_type_ids is all zeros
// for a single-sentence input per the BERT single-sequence convention.
func TestEncodeText_TokenTypeIdsAllZero(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	_, _, typeIds, err := encodeText(tk, "hello world")
	if err != nil {
		t.Fatalf(`encodeText("hello world") error = %v; want nil`, err)
	}
	if len(typeIds) == 0 {
		t.Fatal("encodeText returned empty typeIds")
	}
	if !allZeroInt64(typeIds) {
		t.Errorf("typeIds = %v; want all zeros for single-sentence input", typeIds)
	}
}

// ----------------------------------------------------------------------------
// encodeText — truncation at 256
// ----------------------------------------------------------------------------

// TestEncodeText_TruncationAt256 is an acceptance-criteria test from CR-04:
// encoding a string of 400 single-token words must yield exactly 256 ids, 256
// mask values, and 256 type IDs after truncation.
func TestEncodeText_TruncationAt256(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	longText := generate400WordText()

	ids, mask, typeIds, err := encodeText(tk, longText)
	if err != nil {
		t.Fatalf("encodeText(400-word text) error = %v; want nil", err)
	}

	if len(ids) != tokMaxSeqLen {
		t.Errorf("len(ids) = %d; want %d (truncated to maxSeqLen)", len(ids), tokMaxSeqLen)
	}
	if len(mask) != tokMaxSeqLen {
		t.Errorf("len(mask) = %d; want %d (truncated to maxSeqLen)", len(mask), tokMaxSeqLen)
	}
	if len(typeIds) != tokMaxSeqLen {
		t.Errorf("len(typeIds) = %d; want %d (truncated to maxSeqLen)", len(typeIds), tokMaxSeqLen)
	}
}

// TestEncodeText_TruncationAt256_CLSSEPPreserved verifies that after truncation
// the CLS token is still first and the SEP token is still last.
func TestEncodeText_TruncationAt256_CLSSEPPreserved(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	ids, _, _, err := encodeText(tk, generate400WordText())
	if err != nil {
		t.Fatalf("encodeText(400-word text) error = %v; want nil", err)
	}
	if len(ids) == 0 {
		t.Fatal("encodeText returned empty ids after truncation")
	}
	if ids[0] != clsTokenID {
		t.Errorf("ids[0] after truncation = %d; want %d (CLS)", ids[0], clsTokenID)
	}
	if ids[len(ids)-1] != sepTokenID {
		t.Errorf("ids[last] after truncation = %d; want %d (SEP)", ids[len(ids)-1], sepTokenID)
	}
}

// ----------------------------------------------------------------------------
// encodeText — empty string input
// ----------------------------------------------------------------------------

// TestEncodeText_EmptyString_Length2 is an acceptance-criteria test from CR-04:
// encoding an empty string must produce exactly 2 token IDs ([CLS] and [SEP])
// with no error.
func TestEncodeText_EmptyString_Length2(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	ids, mask, typeIds, err := encodeText(tk, "")
	if err != nil {
		t.Fatalf(`encodeText("") error = %v; want nil`, err)
	}

	const wantLen = 2
	if len(ids) != wantLen {
		t.Errorf("len(ids) = %d; want %d ([CLS] [SEP])", len(ids), wantLen)
	}
	if len(mask) != wantLen {
		t.Errorf("len(mask) = %d; want %d", len(mask), wantLen)
	}
	if len(typeIds) != wantLen {
		t.Errorf("len(typeIds) = %d; want %d", len(typeIds), wantLen)
	}
}

// TestEncodeText_EmptyString_CLSSEPTokenIds verifies that the two token IDs
// produced for an empty string are exactly CLS (101) followed by SEP (102).
func TestEncodeText_EmptyString_CLSSEPTokenIds(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	ids, _, _, err := encodeText(tk, "")
	if err != nil {
		t.Fatalf(`encodeText("") error = %v; want nil`, err)
	}
	if len(ids) < 2 {
		t.Fatalf("len(ids) = %d; want at least 2", len(ids))
	}
	if ids[0] != clsTokenID {
		t.Errorf("ids[0] = %d; want %d (CLS)", ids[0], clsTokenID)
	}
	if ids[1] != sepTokenID {
		t.Errorf("ids[1] = %d; want %d (SEP)", ids[1], sepTokenID)
	}
}

// TestEncodeText_EmptyString_MaskBoth1 is an acceptance-criteria test from
// CR-04: encoding "" must produce mask = [1, 1] — both special tokens are real
// tokens, not padding positions.
func TestEncodeText_EmptyString_MaskBoth1(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	_, mask, _, err := encodeText(tk, "")
	if err != nil {
		t.Fatalf(`encodeText("") error = %v; want nil`, err)
	}
	if len(mask) < 2 {
		t.Fatalf("len(mask) = %d; want at least 2", len(mask))
	}
	if mask[0] != 1 {
		t.Errorf("mask[0] = %d; want 1 (CLS is a real token)", mask[0])
	}
	if mask[1] != 1 {
		t.Errorf("mask[1] = %d; want 1 (SEP is a real token)", mask[1])
	}
}

// TestEncodeText_EmptyString_TokenTypeIdsZero verifies that token_type_ids for
// an empty string is all zeros.
func TestEncodeText_EmptyString_TokenTypeIdsZero(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	_, _, typeIds, err := encodeText(tk, "")
	if err != nil {
		t.Fatalf(`encodeText("") error = %v; want nil`, err)
	}
	if !allZeroInt64(typeIds) {
		t.Errorf("typeIds = %v; want all zeros for empty string", typeIds)
	}
}

// ----------------------------------------------------------------------------
// encodeBatch — row alignment and slice lengths
// ----------------------------------------------------------------------------

// TestEncodeBatch_SeqLenIsMaxEncoding is an acceptance-criteria test from
// CR-04: seqLen must equal the length of the longer row's individual encoding,
// confirming that all rows are padded to the longest sequence in the batch.
func TestEncodeBatch_SeqLenIsMaxEncoding(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	shorter := "hello"
	longer := "hello world how are you today"

	// Encode the longer text individually to determine the expected seqLen.
	longerIds, _, _, err := encodeText(tk, longer)
	if err != nil {
		t.Fatalf("encodeText(%q) error = %v; want nil", longer, err)
	}

	_, _, _, seqLen, err := encodeBatch(tk, []string{shorter, longer})
	if err != nil {
		t.Fatalf("encodeBatch() error = %v; want nil", err)
	}

	if seqLen != len(longerIds) {
		t.Errorf("seqLen = %d; want %d (length of longer row's individual encoding)", seqLen, len(longerIds))
	}
}

// TestEncodeBatch_SliceLengths is an acceptance-criteria test from CR-04: all
// three output slices (ids, mask, typeIds) must have length len(texts) * seqLen.
func TestEncodeBatch_SliceLengths(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	texts := []string{"hello", "hello world how are you today"}
	ids, mask, typeIds, seqLen, err := encodeBatch(tk, texts)
	if err != nil {
		t.Fatalf("encodeBatch() error = %v; want nil", err)
	}

	wantLen := len(texts) * seqLen
	if len(ids) != wantLen {
		t.Errorf("len(ids) = %d; want %d (batch * seqLen)", len(ids), wantLen)
	}
	if len(mask) != wantLen {
		t.Errorf("len(mask) = %d; want %d (batch * seqLen)", len(mask), wantLen)
	}
	if len(typeIds) != wantLen {
		t.Errorf("len(typeIds) = %d; want %d (batch * seqLen)", len(typeIds), wantLen)
	}
}

// ----------------------------------------------------------------------------
// encodeBatch — mask correctness (padding vs. real tokens)
// ----------------------------------------------------------------------------

// TestEncodeBatch_ShortRowMask is an acceptance-criteria test from CR-04: the
// shorter row's mask must have 1s at every real-token position followed by 0s
// at every padding position.
func TestEncodeBatch_ShortRowMask(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	shorter := "hello"
	longer := "hello world how are you today"

	// Encode the shorter text individually to know its real-token count.
	shorterIds, _, _, err := encodeText(tk, shorter)
	if err != nil {
		t.Fatalf("encodeText(%q) error = %v; want nil", shorter, err)
	}
	shortLen := len(shorterIds)

	_, mask, _, seqLen, err := encodeBatch(tk, []string{shorter, longer})
	if err != nil {
		t.Fatalf("encodeBatch() error = %v; want nil", err)
	}

	// Precondition: the longer text must actually be longer; otherwise padding
	// cannot be verified with these specific inputs. A failure here indicates
	// the test data is wrong, not the implementation — use Fatalf, not Skipf.
	if seqLen <= shortLen {
		t.Fatalf("precondition failed: seqLen (%d) <= shortLen (%d); test inputs must produce different-length encodings", seqLen, shortLen)
	}

	// Row 0 occupies mask[0:seqLen] in the flat row-major layout.
	shortMask := mask[:seqLen]

	for i := 0; i < shortLen; i++ {
		if shortMask[i] != 1 {
			t.Errorf("mask[%d] = %d; want 1 (real token in shorter row)", i, shortMask[i])
		}
	}
	for i := shortLen; i < seqLen; i++ {
		if shortMask[i] != 0 {
			t.Errorf("mask[%d] = %d; want 0 (padding in shorter row)", i, shortMask[i])
		}
	}
}

// TestEncodeBatch_LongRowMaskAllOnes is an acceptance-criteria test from CR-04:
// the longer (longest) row in a batch must have all mask values equal to 1
// because it needs no padding.
func TestEncodeBatch_LongRowMaskAllOnes(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	shorter := "hello"
	longer := "hello world how are you today"

	_, mask, _, seqLen, err := encodeBatch(tk, []string{shorter, longer})
	if err != nil {
		t.Fatalf("encodeBatch() error = %v; want nil", err)
	}

	// Row 1 occupies mask[seqLen:2*seqLen] in the flat row-major layout.
	longMask := mask[seqLen : 2*seqLen]

	if !allOneInt64(longMask) {
		t.Errorf("longer row mask = %v; want all 1s (longest row has no padding)", longMask)
	}
}

// ----------------------------------------------------------------------------
// encodeBatch — token_type_ids
// ----------------------------------------------------------------------------

// TestEncodeBatch_TokenTypeIdsAllZero verifies that all token_type_ids values
// in a batch are zero (single-sentence input convention per CR-04).
func TestEncodeBatch_TokenTypeIdsAllZero(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	_, _, typeIds, _, err := encodeBatch(tk, []string{"hello", "hello world how are you today"})
	if err != nil {
		t.Fatalf("encodeBatch() error = %v; want nil", err)
	}
	if !allZeroInt64(typeIds) {
		t.Errorf("typeIds = %v; want all zeros for single-sentence batch", typeIds)
	}
}

// ----------------------------------------------------------------------------
// encodeBatch — seqLen upper bound
// ----------------------------------------------------------------------------

// TestEncodeBatch_SeqLenNeverExceeds256 is an acceptance-criteria test from
// CR-04: seqLen must not exceed 256 even when every text in the batch would
// individually produce more than 256 tokens before truncation.
func TestEncodeBatch_SeqLenNeverExceeds256(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	longText := generate400WordText()

	_, _, _, seqLen, err := encodeBatch(tk, []string{longText, longText})
	if err != nil {
		t.Fatalf("encodeBatch(400-word texts) error = %v; want nil", err)
	}
	if seqLen > tokMaxSeqLen {
		t.Errorf("seqLen = %d; want <= %d (truncation upper bound)", seqLen, tokMaxSeqLen)
	}
}

// ----------------------------------------------------------------------------
// encodeBatch — edge inputs (empty and nil slice)
// ----------------------------------------------------------------------------

// TestEncodeBatch_EmptySlice is an acceptance-criteria test from CR-04: passing
// an empty (non-nil) slice must return empty output slices, seqLen == 0, and
// no error.
func TestEncodeBatch_EmptySlice(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	ids, mask, typeIds, seqLen, err := encodeBatch(tk, []string{})
	if err != nil {
		t.Fatalf("encodeBatch(empty slice) error = %v; want nil", err)
	}
	if len(ids) != 0 {
		t.Errorf("len(ids) = %d; want 0 for empty batch", len(ids))
	}
	if len(mask) != 0 {
		t.Errorf("len(mask) = %d; want 0 for empty batch", len(mask))
	}
	if len(typeIds) != 0 {
		t.Errorf("len(typeIds) = %d; want 0 for empty batch", len(typeIds))
	}
	if seqLen != 0 {
		t.Errorf("seqLen = %d; want 0 for empty batch", seqLen)
	}
}

// TestEncodeBatch_NilSlice is an acceptance-criteria test from CR-04: passing
// a nil slice must return empty output slices, seqLen == 0, and no error.
func TestEncodeBatch_NilSlice(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	ids, mask, typeIds, seqLen, err := encodeBatch(tk, nil)
	if err != nil {
		t.Fatalf("encodeBatch(nil) error = %v; want nil", err)
	}
	if len(ids) != 0 {
		t.Errorf("len(ids) = %d; want 0 for nil batch", len(ids))
	}
	if len(mask) != 0 {
		t.Errorf("len(mask) = %d; want 0 for nil batch", len(mask))
	}
	if len(typeIds) != 0 {
		t.Errorf("len(typeIds) = %d; want 0 for nil batch", len(typeIds))
	}
	if seqLen != 0 {
		t.Errorf("seqLen = %d; want 0 for nil batch", seqLen)
	}
}

// ----------------------------------------------------------------------------
// encodeBatch — padding token IDs
// ----------------------------------------------------------------------------

// TestEncodeBatch_PaddingIdsArePadToken verifies that the padded positions in
// the shorter row's ids slice contain the BERT pad token ID (0). The CR
// specifies "shorter rows are right-padded with the pad token id"; this test
// confirms the actual id values, not just the mask values.
func TestEncodeBatch_PaddingIdsArePadToken(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	shorter := "hello"
	longer := "hello world how are you today"

	// Encode the shorter text individually to know its real-token count.
	shorterIds, _, _, err := encodeText(tk, shorter)
	if err != nil {
		t.Fatalf("encodeText(%q) error = %v; want nil", shorter, err)
	}
	shortLen := len(shorterIds)

	ids, _, _, seqLen, err := encodeBatch(tk, []string{shorter, longer})
	if err != nil {
		t.Fatalf("encodeBatch() error = %v; want nil", err)
	}
	if seqLen <= shortLen {
		t.Fatalf("precondition failed: seqLen (%d) <= shortLen (%d); test inputs must produce different-length encodings", seqLen, shortLen)
	}

	// Row 0 occupies ids[0:seqLen] in the flat row-major layout.
	// Positions [shortLen:seqLen] are padding and must contain padTokenID.
	shortRowIds := ids[:seqLen]
	for i := shortLen; i < seqLen; i++ {
		if shortRowIds[i] != padTokenID {
			t.Errorf("ids[%d] = %d; want %d (pad token at padding position in shorter row)", i, shortRowIds[i], padTokenID)
		}
	}
}

// ----------------------------------------------------------------------------
// encodeBatch — empty-string element within a batch
// ----------------------------------------------------------------------------

// TestEncodeBatch_WithEmptyStringElement verifies that encodeBatch handles a
// batch where one element is an empty string. The empty string must encode to
// [CLS][SEP] (length 2) and be padded out to seqLen; its mask must be [1,1]
// followed by 0s. This exercises both the empty-string path (tested separately
// via encodeText) and the batch-padding logic together.
func TestEncodeBatch_WithEmptyStringElement(t *testing.T) {
	tk, err := loadTokenizer(testTokenizerPath)
	if err != nil {
		t.Fatalf("loadTokenizer error = %v; want nil", err)
	}

	// "" encodes to [CLS, SEP] (length 2). "hello" encodes to a longer
	// sequence, so seqLen > 2 and the empty-string row will be padded.
	texts := []string{"", "hello"}
	ids, mask, typeIds, seqLen, err := encodeBatch(tk, texts)
	if err != nil {
		t.Fatalf(`encodeBatch(["", "hello"]) error = %v; want nil`, err)
	}

	// seqLen must be > 2 since "hello" encodes to more than [CLS][SEP].
	if seqLen <= 2 {
		t.Fatalf("seqLen = %d; want > 2 (\"hello\" produces more than 2 tokens)", seqLen)
	}

	// All three slices must have length batch * seqLen.
	wantLen := len(texts) * seqLen
	if len(ids) != wantLen {
		t.Errorf("len(ids) = %d; want %d (batch * seqLen)", len(ids), wantLen)
	}
	if len(mask) != wantLen {
		t.Errorf("len(mask) = %d; want %d (batch * seqLen)", len(mask), wantLen)
	}
	if len(typeIds) != wantLen {
		t.Errorf("len(typeIds) = %d; want %d (batch * seqLen)", len(typeIds), wantLen)
	}

	// Row 0 (empty string) occupies [0:seqLen]. First two tokens must be
	// CLS and SEP; the rest are padding.
	emptyRowIds := ids[:seqLen]
	if emptyRowIds[0] != clsTokenID {
		t.Errorf("empty-string row ids[0] = %d; want %d (CLS)", emptyRowIds[0], clsTokenID)
	}
	if emptyRowIds[1] != sepTokenID {
		t.Errorf("empty-string row ids[1] = %d; want %d (SEP)", emptyRowIds[1], sepTokenID)
	}
	for i := 2; i < seqLen; i++ {
		if emptyRowIds[i] != padTokenID {
			t.Errorf("empty-string row ids[%d] = %d; want %d (pad token)", i, emptyRowIds[i], padTokenID)
		}
	}

	// Mask for the empty-string row: positions 0 and 1 are real tokens (1),
	// positions 2..seqLen-1 are padding (0).
	emptyRowMask := mask[:seqLen]
	if emptyRowMask[0] != 1 {
		t.Errorf("empty-string row mask[0] = %d; want 1 (CLS is a real token)", emptyRowMask[0])
	}
	if emptyRowMask[1] != 1 {
		t.Errorf("empty-string row mask[1] = %d; want 1 (SEP is a real token)", emptyRowMask[1])
	}
	for i := 2; i < seqLen; i++ {
		if emptyRowMask[i] != 0 {
			t.Errorf("empty-string row mask[%d] = %d; want 0 (padding)", i, emptyRowMask[i])
		}
	}

	// token_type_ids must be all zeros.
	if !allZeroInt64(typeIds) {
		t.Errorf("typeIds = %v; want all zeros for single-sentence batch with empty element", typeIds)
	}
}
