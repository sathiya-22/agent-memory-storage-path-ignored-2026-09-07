# Use the official Golang image to create a build artifact
FROM golang:1.20-alpine AS builder

# Set the current working directory inside the container
WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the Go application
RUN go build -o /memory-proxy main.go

# Use a minimal image for the final stage
FROM alpine:latest

# Set the working directory
WORKDIR /root/

# Copy the compiled executable from the builder stage
COPY --from=builder /memory-proxy .

# Expose the port the app runs on
EXPOSE 8080

# Command to run the executable
# Default to storing memory in /data, which can be mounted as a volume
CMD ["./memory-proxy", "--path", "/data"]
