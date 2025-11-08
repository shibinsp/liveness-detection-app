# Build stage
FROM golang:1.22-alpine AS builder

# Install build dependencies
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=1 is required for SQLite
ENV CGO_ENABLED=1
RUN go build -o liveness-backend ./main.go

# Runtime stage
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates sqlite

# Create app directory
WORKDIR /app

# Create data directory
RUN mkdir -p /data

# Copy binary from builder
COPY --from=builder /app/liveness-backend .

# Copy models directory if it exists
COPY --from=builder /app/models ./models

# Expose port
EXPOSE 8080

# Run the application
CMD ["./liveness-backend"]

