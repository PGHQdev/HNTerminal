package sentex

import (
	"math"
	"testing"
)

// approxEqualF32 reports whether a and b differ by no more than 1e-6.
func approxEqualF32(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= 1e-6
}

// hasNaN reports whether any element of vs is NaN.
func hasNaN(vs []float32) bool {
	for _, v := range vs {
		if math.IsNaN(float64(v)) {
			return true
		}
	}
	return false
}

// --------------------------------------------------------------------------
// meanPool
// --------------------------------------------------------------------------

// TestMeanPool_HandcomputedFixture verifies meanPool against a 2×3×2 hand-computed
// fixture that includes at least one masked-out token position in each batch row.
//
// Shape: batch=2, seqLen=3, dim=2.
//
// Batch 0: tokens 0 and 1 are active (mask=1), token 2 is masked out (mask=0).
//
//	expected row 0 = [(1+3)/2, (2+4)/2] = [2.0, 3.0]
//
// Batch 1: tokens 0 and 2 are active, token 1 is masked out.
//
//	expected row 1 = [(7+11)/2, (8+12)/2] = [9.0, 10.0]
func TestMeanPool_HandcomputedFixture(t *testing.T) {
	// hidden layout: hidden[b*seqLen*dim + t*dim + d]
	hidden := []float32{
		// b=0
		1.0, 2.0, // t=0  active
		3.0, 4.0, // t=1  active
		5.0, 6.0, // t=2  masked out
		// b=1
		7.0, 8.0,   // t=0  active
		9.0, 10.0,  // t=1  masked out
		11.0, 12.0, // t=2  active
	}
	// mask layout: mask[b*seqLen + t]
	mask := []int64{
		1, 1, 0, // b=0
		1, 0, 1, // b=1
	}

	want := []float32{2.0, 3.0, 9.0, 10.0}

	got := meanPool(hidden, mask, 2, 3, 2)

	if len(got) != len(want) {
		t.Fatalf("meanPool returned %d elements, want %d", len(got), len(want))
	}
	for i, w := range want {
		if !approxEqualF32(got[i], w) {
			t.Errorf("meanPool[%d] = %v, want %v (tolerance 1e-6)", i, got[i], w)
		}
	}
}

// TestMeanPool_AllZeroMaskRow verifies that a batch row whose attention mask is
// entirely zero produces an all-zero output row with no NaN and no panic.
// The adjacent batch row (with a valid mask) must still be computed correctly.
func TestMeanPool_AllZeroMaskRow(t *testing.T) {
	// batch=2, seqLen=2, dim=2
	// b=0: all tokens masked → output must be [0, 0], no NaN, no panic
	// b=1: both tokens active → output = [(6+2)/2, (8+4)/2] = [4.0, 6.0]
	hidden := []float32{
		// b=0
		1.0, 2.0, // t=0
		3.0, 4.0, // t=1
		// b=1
		6.0, 8.0, // t=0
		2.0, 4.0, // t=1
	}
	mask := []int64{
		0, 0, // b=0: all masked
		1, 1, // b=1: all active
	}

	got := meanPool(hidden, mask, 2, 2, 2)

	if hasNaN(got) {
		t.Fatal("meanPool produced NaN for all-zero mask row")
	}
	// b=0: must be all zeros
	if got[0] != 0.0 || got[1] != 0.0 {
		t.Errorf("meanPool all-zero-mask row = [%v, %v], want [0, 0]", got[0], got[1])
	}
	// b=1: normal average
	if !approxEqualF32(got[2], 4.0) || !approxEqualF32(got[3], 6.0) {
		t.Errorf("meanPool valid row = [%v, %v], want [4.0, 6.0]", got[2], got[3])
	}
}

// TestMeanPool_OutputLength verifies that meanPool always returns a slice whose
// length is exactly batch*dim, regardless of the seqLen.
func TestMeanPool_OutputLength(t *testing.T) {
	tests := []struct {
		batch, seqLen, dim int
	}{
		{1, 1, 1},
		{1, 5, 4},
		{2, 3, 2},
		{3, 8, 384},
	}
	for _, tc := range tests {
		hidden := make([]float32, tc.batch*tc.seqLen*tc.dim)
		mask := make([]int64, tc.batch*tc.seqLen)
		for i := range mask {
			mask[i] = 1
		}
		got := meanPool(hidden, mask, tc.batch, tc.seqLen, tc.dim)
		wantLen := tc.batch * tc.dim
		if len(got) != wantLen {
			t.Errorf("batch=%d seqLen=%d dim=%d: len(meanPool)=%d, want %d",
				tc.batch, tc.seqLen, tc.dim, len(got), wantLen)
		}
	}
}

// --------------------------------------------------------------------------
// l2Normalize
// --------------------------------------------------------------------------

// TestL2Normalize_StandardVector verifies l2Normalize on the vector [3, 4, 0, 0]
// with batch=1, dim=4 produces [0.6, 0.8, 0, 0] within 1e-6 tolerance.
// norm([3,4,0,0]) = 5, so each element is divided by 5.
func TestL2Normalize_StandardVector(t *testing.T) {
	vecs := []float32{3, 4, 0, 0}
	l2Normalize(vecs, 1, 4)

	want := []float32{0.6, 0.8, 0.0, 0.0}
	for i, w := range want {
		if !approxEqualF32(vecs[i], w) {
			t.Errorf("l2Normalize[%d] = %v, want %v (tolerance 1e-6)", i, vecs[i], w)
		}
	}
}

// TestL2Normalize_ZeroRow verifies that an all-zero input row is left as all zeros
// after normalization, with no NaN introduced (no divide-by-zero).
func TestL2Normalize_ZeroRow(t *testing.T) {
	vecs := []float32{0, 0, 0, 0}
	l2Normalize(vecs, 1, 4)

	if hasNaN(vecs) {
		t.Fatal("l2Normalize introduced NaN for all-zero row")
	}
	for i, v := range vecs {
		if v != 0.0 {
			t.Errorf("l2Normalize zero row[%d] = %v, want 0", i, v)
		}
	}
}

// TestL2Normalize_TwoRowsIndependent verifies that l2Normalize normalizes each
// row of a batch independently, using that row's own norm — not a combined norm.
//
// Row 0: [3, 4, 0, 0],  norm=5  → [0.6, 0.8, 0.0, 0.0]
// Row 1: [0, 0, 6, 8],  norm=10 → [0.0, 0.0, 0.6, 0.8]
//
// If row 1 were incorrectly normalised by row 0's norm (5) instead of its own
// norm (10) the result would be [0, 0, 1.2, 1.6], which is not unit-length.
func TestL2Normalize_TwoRowsIndependent(t *testing.T) {
	vecs := []float32{3, 4, 0, 0, 0, 0, 6, 8}
	l2Normalize(vecs, 2, 4)

	wantRow0 := []float32{0.6, 0.8, 0.0, 0.0}
	wantRow1 := []float32{0.0, 0.0, 0.6, 0.8}

	for i, w := range wantRow0 {
		if !approxEqualF32(vecs[i], w) {
			t.Errorf("l2Normalize row0[%d] = %v, want %v", i, vecs[i], w)
		}
	}
	for i, w := range wantRow1 {
		if !approxEqualF32(vecs[4+i], w) {
			t.Errorf("l2Normalize row1[%d] = %v, want %v", i, vecs[4+i], w)
		}
	}
}

// TestL2Normalize_ZeroRowInBatch verifies that a zero row inside a multi-row
// batch does not produce NaN and leaves that row as all zeros, while adjacent
// non-zero rows are still normalised correctly.
func TestL2Normalize_ZeroRowInBatch(t *testing.T) {
	// Row 0: all zeros      → [0, 0, 0, 0] (norm is 0, no NaN)
	// Row 1: [3, 4, 0, 0]   → [0.6, 0.8, 0, 0]
	vecs := []float32{0, 0, 0, 0, 3, 4, 0, 0}
	l2Normalize(vecs, 2, 4)

	if hasNaN(vecs) {
		t.Fatal("l2Normalize introduced NaN for zero row inside batch")
	}
	// Row 0 must remain all zeros.
	for i := 0; i < 4; i++ {
		if vecs[i] != 0.0 {
			t.Errorf("l2Normalize zero row (in batch)[%d] = %v, want 0", i, vecs[i])
		}
	}
	// Row 1 must be normalised correctly.
	wantRow1 := []float32{0.6, 0.8, 0.0, 0.0}
	for i, w := range wantRow1 {
		if !approxEqualF32(vecs[4+i], w) {
			t.Errorf("l2Normalize row1[%d] = %v, want %v", i, vecs[4+i], w)
		}
	}
}
