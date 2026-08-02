#!/bin/sh
# Fetch the all-MiniLM-L6-v2 ONNX weights and tokenizer into the HuggingFace
# cache layout that go-sentex expects. Run it on a developer machine or in a
# Docker build stage; production containers must never reach HuggingFace.
#
# Expected digests come from assets/embeddings/model_checksums.txt, which the
# backend also compiles into its binary, so the fetcher and the runtime check
# cannot drift apart.
#
# Usage: HNTERMINAL_EMBED_MODEL=<cache root> scripts/fetch-embed-model.sh
set -eu

ROOT="${HNTERMINAL_EMBED_MODEL:-assets/embeddings/hf}"
DIR="$ROOT/hub/models--sentence-transformers--all-MiniLM-L6-v2"
MANIFEST="${HNTERMINAL_EMBED_CHECKSUMS:-$(dirname "$0")/../assets/embeddings/model_checksums.txt}"
BASE="https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main"

sha256_of() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d' ' -f1
	else
		shasum -a 256 "$1" | cut -d' ' -f1
	fi
}

want_sum() {
	awk -v name="$1" '$2 == name { print $1 }' "$MANIFEST"
}

fetch() {
	url="$1"
	dest="$2"
	want="$(want_sum "$(basename "$dest")")"
	if [ -z "$want" ]; then
		echo "no checksum for $(basename "$dest") in $MANIFEST" >&2
		exit 1
	fi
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

if [ ! -f "$MANIFEST" ]; then
	echo "checksum manifest not found at $MANIFEST" >&2
	exit 1
fi

mkdir -p "$DIR"
fetch "$BASE/onnx/model.onnx" "$DIR/model.onnx"
fetch "$BASE/tokenizer.json" "$DIR/tokenizer.json"
