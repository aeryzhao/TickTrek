FROM golang:1.21 AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the Go app
# Use CGO_ENABLED=1 because go-sqlite3 requires it
RUN CGO_ENABLED=1 GOOS=linux go build -o main .

######## Start a new stage from scratch #######
FROM debian:bookworm-slim

WORKDIR /app

# Install ca-certificates for HTTPS requests if needed
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

# Copy the Pre-built binary file from the previous stage
COPY --from=builder /app/main .

# Ensure data directory exists
RUN mkdir -p data

# Expose port 8080
EXPOSE 8080

# Command to run the executable
CMD ["./main"]
