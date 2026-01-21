# Build Stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install git and certificates
RUN apk add --no-cache git ca-certificates

# Copy go mod/sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o bot cmd/bot/main.go

# Runtime Stage
FROM alpine:latest

WORKDIR /app

# Install certificates
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/bot .

# Expose port (Render sets $PORT dynamically, but exposing 8000 is good practice)
EXPOSE 8000

# Run
CMD ["./bot"]
