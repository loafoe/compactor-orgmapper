FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install git for go mod download
RUN apk add --no-cache git

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o compactor-orgmapper .

# Final stage
FROM alpine:3.21

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /app/compactor-orgmapper /app/
COPY config.yaml /app/config.yaml

USER 65532:65532

ENTRYPOINT ["/app/compactor-orgmapper"]
CMD ["--config", "/app/config.yaml"]
