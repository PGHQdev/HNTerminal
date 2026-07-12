FROM golang:1.25-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /hnmax .

FROM gcr.io/distroless/static-debian12
COPY --from=build /hnmax /hnmax
EXPOSE 8080
ENTRYPOINT ["/hnmax"]
