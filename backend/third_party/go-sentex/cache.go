package sentex

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	hfHubSegment   = "hub"
	hfModelRepoDir = "models--sentence-transformers--all-MiniLM-L6-v2"
)

// hfCacheRoot returns the base HuggingFace cache directory.
//
// If the HF_HOME environment variable is set and non-empty its value is
// returned verbatim. Otherwise the path is derived from os.UserCacheDir():
//
//	<UserCacheDir>/huggingface
//
// If HF_HOME is unset and os.UserCacheDir returns an error, that error is
// propagated to the caller.
func hfCacheRoot() (string, error) {
	if hfHome := os.Getenv("HF_HOME"); hfHome != "" {
		return hfHome, nil
	}
	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("hfCacheRoot: %w", err)
	}
	return filepath.Join(userCacheDir, "huggingface"), nil
}

// modelCacheDir returns the HuggingFace Hub cache directory that holds the
// sentence-transformers/all-MiniLM-L6-v2 model files:
//
//	<hfCacheRoot>/hub/models--sentence-transformers--all-MiniLM-L6-v2
func modelCacheDir() (string, error) {
	root, err := hfCacheRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, hfHubSegment, hfModelRepoDir), nil
}

// modelFilePath returns the on-disk path for the model ONNX file:
//
//	<modelCacheDir>/model.onnx
func modelFilePath() (string, error) {
	dir, err := modelCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "model.onnx"), nil
}

// tokenizerFilePath returns the on-disk path for the tokenizer JSON file:
//
//	<modelCacheDir>/tokenizer.json
func tokenizerFilePath() (string, error) {
	dir, err := modelCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "tokenizer.json"), nil
}
