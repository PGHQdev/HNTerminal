#!/bin/sh
# Fetch the all-MiniLM-L6-v2 ONNX weights and tokenizer into the HuggingFace
# cache layout that go-sentex expects. Run it on a developer machine or in a
# Docker build stage; production containers must never reach HuggingFace.
#
# Usage: HNTERMINAL_EMBED_MODEL=<cache root> scripts/fetch-embed-model.sh
set -eu

ROOT="${HNTERMINAL_EMBED_MODEL:-assets/embeddings/hf}"
DIR="$ROOT/hub/models--sentence-transformers--all-MiniLM-L6-v2"
BASE="https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main"

MODEL_SHA256="6fd5d72fe4589f189f8ebc006442dbb529bb7ce38f8082112682524616046452"
TOKENIZER_SHA256="be50c3628f2bf5bb5e3a7f17b1f74611b2561a3a27eeab05e5aa30f411572037"

sha256_of() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d' ' -f1
	else
		shasum -a 256 "$1" | cut -d' ' -f1
	fi
}

fetch() {
	url="$1"
	dest="$2"
	want="$3"
	if [ -f "$dest" ] && [ "$(sha256_of "$dest")" = "$want" ]; then
		echo "cached $dest"
		return 0
	fi
	echo "downloading $url"
	curl -fsSL --retry 3 -o "$dest.tmp" "$url"
	got="$(sha256_of "$dest.tmp")"
	if [ "$got" != "$want" ]; then
		rm -f "$dest.tmp"
		echo "checksum mismatch for $url: want $want got $got" >&2
		exit 1
	fi
	mv "$dest.tmp" "$dest"
	echo "installed $dest"
}

mkdir -p "$DIR"
fetch "$BASE/onnx/model.onnx" "$DIR/model.onnx" "$MODEL_SHA256"
fetch "$BASE/tokenizer.json" "$DIR/tokenizer.json" "$TOKENIZER_SHA256"
