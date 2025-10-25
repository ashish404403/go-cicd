# Stage 1: Build the Go binary
FROM golang:1.24.5-alpine AS builder

# Set working directory
WORKDIR /app

# Copy go.mod (if any)
COPY go.mod ./

# Download dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the binary
RUN go build -o go-server .

# Stage 2: Create a lightweight image
FROM alpine:latest

# Install ca-certificates (needed for HTTPS requests)
RUN apk add --no-cache ca-certificates curl

# Set working directory
WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/go-server .

# Expose port 8080
EXPOSE 8080

# Run the binary
CMD ["./go-server"]
