FROM golang:1.24.6-alpine AS builder

# Install dependencies
RUN apk add --no-cache gcc musl-dev


# Set working directory
WORKDIR /app

# Copy and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o buglens ./cmd/server/

# Runtime stage
FROM alpine:latest

# Set working directory
WORKDIR /app

# Copy binary and static files from builder
COPY --from=builder /app/buglens .
COPY --from=builder /app/static ./static

# Create uploads directory and set permissions
RUN mkdir -p /app/uploads && chmod -R 777 /app/uploads
RUN mkdir -p /app/voices && chmod -R 777 /app/voices

# Expose port
EXPOSE 8000

# Run the application
CMD ["./buglens"]
