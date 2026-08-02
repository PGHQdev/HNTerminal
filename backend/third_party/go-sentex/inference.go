package sentex

import (
	"fmt"

	"github.com/gomlx/gomlx/backends"
	_ "github.com/gomlx/gomlx/backends/simplego"
	"github.com/gomlx/gomlx/pkg/core/graph"
	"github.com/gomlx/gomlx/pkg/core/tensors"
	"github.com/gomlx/gomlx/pkg/ml/context"
	"github.com/gomlx/onnx-gomlx/onnx/parser"
)

// onnxModel holds the GoMLX executor compiled from the ONNX model. It can be
// reused across multiple runONNX calls.
type onnxModel struct {
	exec *context.Exec
}

// loadONNXModel reads the ONNX file at path, parses it with onnx-gomlx, loads
// the model weights into a GoMLX context, and compiles a reusable executor on
// the SimpleGo backend. Returns an error (not a panic) if the file is missing,
// unreadable, or not valid ONNX protobuf.
func loadONNXModel(path string) (*onnxModel, error) {
	// Parse the ONNX file. ParseFile handles the file I/O and protobuf decode;
	// malformed bytes will surface as an error here.
	om, err := parser.ParseFile(path)
	if err != nil {
		return nil, fmt.Errorf("parse ONNX model %q: %w", path, err)
	}

	// Acquire the SimpleGo backend (registered via side-effect import above).
	backend, err := backends.New()
	if err != nil {
		return nil, fmt.Errorf("create GoMLX backend: %w", err)
	}

	// Create a GoMLX context and upload all ONNX weights into it.
	ctx := context.New()
	if err := om.VariablesToContext(ctx); err != nil {
		return nil, fmt.Errorf("load ONNX variables into context: %w", err)
	}

	// Compile a reusable executor. The closure captures om so that the ONNX
	// computation graph is built once and cached by the executor.
	exec, err := context.NewExec(backend, ctx,
		func(ctx *context.Context, inputIDs, attentionMask, tokenTypeIDs *graph.Node) *graph.Node {
			g := inputIDs.Graph()
			outputs := om.CallGraph(ctx, g, map[string]*graph.Node{
				"input_ids":      inputIDs,
				"attention_mask": attentionMask,
				"token_type_ids": tokenTypeIDs,
			})
			return outputs[0] // last_hidden_state: [batch, seqLen, 384]
		})
	if err != nil {
		return nil, fmt.Errorf("compile ONNX executor: %w", err)
	}
	// HNTerminal: raise GoMLX's default 32-shape cache. Distinct title lengths
	// otherwise exhaust the cache mid-poll and Embed fails for the rest of the
	// process lifetime (start-order-dependent tagging).
	exec.SetMaxCache(512)

	return &onnxModel{exec: exec}, nil
}

// runONNX executes one forward pass through the ONNX model. ids, mask, and
// typeIds are flattened row-major slices of length batch*seqLen. The returned
// hidden slice is flattened row-major of length batch*seqLen*dim, and dim is
// 384 for all-MiniLM-L6-v2.
func runONNX(m *onnxModel, ids, mask, typeIds []int64, batch, seqLen int) (hidden []float32, dim int, err error) {
	// Wrap the flat int64 slices as [batch, seqLen] tensors.
	idsTensor := tensors.FromFlatDataAndDimensions(ids, batch, seqLen)
	maskTensor := tensors.FromFlatDataAndDimensions(mask, batch, seqLen)
	typeIDsTensor := tensors.FromFlatDataAndDimensions(typeIds, batch, seqLen)

	// Execute the compiled graph.
	outputs, execErr := m.exec.Exec(idsTensor, maskTensor, typeIDsTensor)
	if execErr != nil {
		return nil, 0, fmt.Errorf("ONNX forward pass: %w", execErr)
	}
	output := outputs[0] // shape [batch, seqLen, dim]

	// Validate output rank and extract the embedding dimension.
	shape := output.Shape()
	if shape.Rank() != 3 {
		return nil, 0, fmt.Errorf("unexpected output rank %d (want 3)", shape.Rank())
	}
	dim = shape.Dimensions[2]

	// Copy the float32 flat data out of the tensor.
	hidden, err = tensors.CopyFlatData[float32](output)
	if err != nil {
		return nil, 0, fmt.Errorf("extract hidden-state flat data: %w", err)
	}

	return hidden, dim, nil
}
