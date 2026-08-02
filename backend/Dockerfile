# The MiniLM weights are fetched and checksummed here, at build time, so the
# runtime image never talks to HuggingFace.
FROM alpine:3.21 AS embed-assets
RUN apk add --no-cache curl
WORKDIR /src
COPY scripts/fetch-embed-model.sh scripts/
COPY assets/embeddings/model_checksums.txt assets/embeddings/
COPY assets/embeddings/tag_prototypes.json /assets/embeddings/tag_prototypes.json
RUN HNTERMINAL_EMBED_MODEL=/assets/embeddings/hf sh scripts/fetch-embed-model.sh

FROM golang:1.25.6-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
# go.mod replaces go-sentex with ./third_party/go-sentex, so `go mod download`
# reads that module's go.mod — it must be copied before the download step.
COPY third_party ./third_party
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /hnterminal .

FROM gcr.io/distroless/static-debian12@sha256:a9fcaedd4c9b59e12dd65d954f0b5044f19b0647a8a3712e77205df9e7b102cd
COPY --from=build /hnterminal /hnterminal
COPY --from=embed-assets /assets /assets
ENV HNTERMINAL_EMBED_MODEL=/assets/embeddings/hf
ENV HNTERMINAL_TAG_PROTOTYPES=/assets/embeddings/tag_prototypes.json
# The loaded model pins ~200MB of live heap, so the default GOGC=100 target
# lets a poll tick peak past 560MB and trip the 512m cgroup limit. Capping the
# soft limit holds the peak near 390MB; raise it in step with mem_limit.
ENV GOMEMLIMIT=384MiB
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/hnterminal"]
