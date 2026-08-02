# Embedding assets

Pass 2 of the topic classifier embeds a story's title and body with
[`all-MiniLM-L6-v2`](https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2)
and takes the cosine similarity against one prototype vector per topical tag.

Inference runs through [`edgetools/go-sentex`](https://github.com/edgetools/go-sentex),
which is pure Go (GoMLX SimpleGo + onnx-gomlx + sugarme/tokenizer). Nothing here
uses cgo, so the `CGO_ENABLED=0` distroless build is unchanged.

## What lives here

| Path | Committed | Contents |
| --- | --- | --- |
| `tag_prototypes.json` | yes | 9 topical tags → 384-d unit-norm vectors |
| `model_checksums.txt` | yes | Expected SHA256 of the two model files |
| `hf/hub/models--sentence-transformers--all-MiniLM-L6-v2/model.onnx` | no (~86MB) | ONNX weights |
| `hf/hub/models--sentence-transformers--all-MiniLM-L6-v2/tokenizer.json` | no | WordPiece tokenizer |

The weights are gitignored. `backend/scripts/fetch-embed-model.sh` downloads and
SHA256-verifies them; the Docker build runs that same script in a dedicated
stage and copies the result into the image, so **the runtime container never
contacts HuggingFace**.

Keeping that promise takes an explicit check at startup. `sentex.LoadModel`
treats a digest mismatch as a reason to re-download, so a truncated or
wrong-version file on disk would otherwise turn into a HuggingFace fetch inside
the container. `initStoryEmbedder` therefore hashes both files against
`model_checksums.txt` *before* handing off to the library, and on any mismatch
logs once and leaves `storyEmbedder` nil — domain, keyword, and `other` tagging
keep working. The same applies to a missing or unreadable asset. Verification
costs a few tens of milliseconds once per process.

`model_checksums.txt` is the single source of truth for those digests: the
backend compiles it in with `go:embed` and the fetch script reads the same file,
so the fetcher and the runtime check cannot drift apart. It is in
`sha256sum -c` format, one `<digest>  <filename>` per line.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `HNTERMINAL_EMBED_MODEL` | `assets/embeddings/hf` | HuggingFace-style cache root holding `hub/models--sentence-transformers--all-MiniLM-L6-v2/` |
| `HNTERMINAL_TAG_PROTOTYPES` | `assets/embeddings/tag_prototypes.json` | Prototype table |

`HF_HOME` is used as the cache root when `HNTERMINAL_EMBED_MODEL` is unset, so a
machine that already has the model from Python's `sentence-transformers` needs
no second copy. The image sets both variables to absolute paths under `/assets`.

## Memory

The parsed graph and weights pin roughly 200MB of live heap for the life of the
process, and each `Embed` churns a few MB. Measured peak RSS while embedding
60 full-length (500 char) inputs back to back:

| `GOMEMLIMIT` | Peak RSS |
| --- | --- |
| unset | 560MB |
| **384MiB** | **390MB** |
| 320MiB | 349MB |

The image therefore sets `GOMEMLIMIT=384MiB`, which is what makes the service
fit in the compose `mem_limit: 512m`. Without it the default `GOGC=100` target
lets a poll tick run past the cgroup limit. Move the two together.

## Prototype blurbs

These are the exact strings embedded to produce `tag_prototypes.json`. They live
in `backend/scripts/gen_tag_prototypes/main.go`; this table is the human-readable
copy. They read like the stories they should match rather than like glossary
entries, because MiniLM is a sentence-similarity model and headline-shaped
prototypes separated a labelled sample far better than keyword lists did.

| Tag | Blurb |
| --- | --- |
| `ai` | Machine learning research: a new neural network model beats the benchmark, and large language models learn to use tools. |
| `business` | Business news: the startup raised a funding round, the company was acquired, and quarterly revenue grew. |
| `databases` | Database engineering: the SQL query planner picks a better index, and the storage engine handles concurrent transactions. |
| `hardware` | Computer hardware: a new processor and GPU are built on a smaller semiconductor process for laptops and embedded boards. |
| `open-source` | Open source: a maintainer releases a new version of a free software project under a permissive licence on a public repository. |
| `policy` | Public policy: the government passes a new law, regulators open an antitrust case, and the court rules on it. |
| `programming` | Software development: writing a compiler, learning a programming language, refactoring code, and debugging a tricky bug. |
| `science` | Scientific research: physicists, biologists, and astronomers publish a study with new measurements and experimental results. |
| `security` | Computer security: attackers exploit a vulnerability, leak private data, and defenders patch the bug and improve encryption. |

There is no prototype for `other`: it is the empty-result fallback, not a topic.

## Threshold

`semanticThreshold` is **0.30**, not the 0.40 the design opened with. MiniLM
scores a short headline against a topic prototype much lower than it scores two
paraphrases of one sentence, so 0.40 never fired on real titles. Measured on a
22-headline labelled sample with the blurbs above (cap 2 tags per story):

| Threshold | Precision | Recall |
| --- | --- | --- |
| 0.25 | 0.86 | 0.60 |
| **0.30** | **0.89** | **0.40** |
| 0.40 | 0.75 | 0.15 |

0.30 leaves every off-topic headline in the sample untagged, which matters more
than recall here: the domain and keyword passes already cover the obvious cases,
and a wrong chip is more visible than a missing one.

## Running with the real model

```sh
make embed-model                 # fetch + verify weights (~90MB, once)
make test-embed                  # go test -tags embedmodel ./...
make tag-prototypes              # regenerate tag_prototypes.json after a blurb change

cd backend && go run .           # poller now logs "embed model loaded from ..."
```

Regenerate the prototypes whenever a blurb changes or the model version moves;
a stale table silently mis-tags stories. `go test ./...` without the build tag
needs none of this — the default suite drives the classifier with a stub
embedder.
