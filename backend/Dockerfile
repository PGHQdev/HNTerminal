FROM golang:1.25.6-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /hnterminal .

FROM gcr.io/distroless/static-debian12@sha256:a9fcaedd4c9b59e12dd65d954f0b5044f19b0647a8a3712e77205df9e7b102cd
COPY --from=build /hnterminal /hnterminal
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/hnterminal"]
