# Start from the official Go image
FROM golang:1.25-alpine3.21 AS builder

# Set the Current Working Directory inside the container
WORKDIR /app


# Copy go.mod and go.sum files
COPY go.mod ./

# Download all dependencies. Dependencies are cached if the go.mod and go.sum files are not changed
RUN go mod download

# Copy the source code
COPY . .


RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -o main .

# Start a new stage from scratch
FROM alpine:3.21


# Set the Current Working Directory inside the container
WORKDIR /app

# Copy the Pre-built binary file from the previous stage
COPY --from=builder /app/main .

# Expose port 8080 to the outside world
EXPOSE 8080

# Command to run the executable
CMD ["./main"]