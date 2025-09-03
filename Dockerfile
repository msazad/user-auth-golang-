# Dockerfile for both development and production

# Start with the official Golang image as the base
FROM golang:1.23-alpine AS dev

# Set the working directory
WORKDIR /app

# Copy go.mod and go.sum files and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code into the container
COPY . .

# Development command (for dev elopment use `go run main.go`)
CMD ["go", "run", "main.go"]

# Production stage (optional)
FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY --from=dev /app .
RUN go build -o main .

# Use a minimal image to run the compiled application
FROM alpine:latest AS prod

WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /app/app.yml .
EXPOSE 8080
CMD ["./main"]

