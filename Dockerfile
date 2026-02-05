# Build stage
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application
# CGO_ENABLED=0 creates a statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -o gateway-manager cmd/server/main.go

# Run stage
FROM alpine:latest

WORKDIR /app

# Install common dependencies
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/gateway-manager .

# Copy static assets (web dashboard)
COPY --from=builder /app/web ./web

# Expose ports
# 8080: Gateway Proxy
# 8081: Admin API & Dashboard
EXPOSE 8080 8081

# Run the application
CMD ["./gateway-manager"]
