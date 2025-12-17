# =========================
# Build stage
# =========================
FROM golang:1.25-alpine AS builder


WORKDIR /app

# Install git (needed for go modules sometimes)
RUN apk add --no-cache git

# Copy go mod files first (better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o server cmd/server/main.go

# =========================
# Runtime stage
# =========================
FROM gcr.io/distroless/base-debian12

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/server .

# Expose application port
EXPOSE 8080

# Run binary
ENTRYPOINT ["/app/server"]
