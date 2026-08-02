package sentex

import "math"

// meanPool reduces a [batch, seqLen, dim] hidden-state tensor (stored as a flat
// []float32) to a [batch, dim] slice by averaging only the token positions where
// the attention mask equals 1.
//
// Layout conventions:
//
//	hidden[b*seqLen*dim + t*dim + d]
//	mask  [b*seqLen + t]
//
// If every mask entry for a given batch row is 0, the corresponding output row
// is left as all zeros (no divide-by-zero, no NaN).
func meanPool(hidden []float32, mask []int64, batch, seqLen, dim int) []float32 {
	out := make([]float32, batch*dim)
	for b := range batch {
		// Count active (unmasked) token positions.
		n := 0
		for t := range seqLen {
			if mask[b*seqLen+t] == 1 {
				n++
			}
		}
		if n == 0 {
			// Leave output row as zeros.
			continue
		}
		// Accumulate the sum over active positions.
		for t := range seqLen {
			if mask[b*seqLen+t] != 1 {
				continue
			}
			for d := range dim {
				out[b*dim+d] += hidden[b*seqLen*dim+t*dim+d]
			}
		}
		// Divide by the active count.
		inv := float32(1.0 / float64(n))
		for d := range dim {
			out[b*dim+d] *= inv
		}
	}
	return out
}

// l2Normalize normalizes each row of vecs (shape [batch, dim], flat) to unit
// Euclidean length in place. Rows with a zero norm are left unchanged (all zeros).
func l2Normalize(vecs []float32, batch, dim int) {
	for b := range batch {
		row := vecs[b*dim : b*dim+dim]
		// Compute squared norm.
		var sumSq float64
		for _, v := range row {
			sumSq += float64(v) * float64(v)
		}
		if sumSq == 0 {
			continue
		}
		inv := float32(1.0 / math.Sqrt(sumSq))
		for i := range row {
			row[i] *= inv
		}
	}
}
