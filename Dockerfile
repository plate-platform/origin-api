FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy plate-auth module first
COPY plate-auth/ ./plate-auth/

# Copy origin go mod files
COPY origin/go.mod origin/go.sum ./origin/
WORKDIR /app/origin
RUN go mod download

# Copy origin source code
COPY origin/ .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o origin .

# Final stage
FROM alpine:3.19

WORKDIR /app

# Install ca-certificates for HTTPS calls
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/origin/origin .
COPY --from=builder /app/origin/config.yaml .

# Expose port
EXPOSE 8081

# Run the service
CMD ["./origin", "serve"]
