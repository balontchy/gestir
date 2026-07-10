# Stage 1: Build the Go binary and compile templates
FROM golang:alpine AS builder

# Install templ
RUN go install github.com/a-h/templ/cmd/templ@latest

WORKDIR /app

# Copy dependency files
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Generate templ files
RUN templ generate

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux go build -o gestir main.go

# Stage 2: Final minimal image
FROM alpine:latest

WORKDIR /app

# Install ca-certificates
RUN apk --no-cache add ca-certificates

# Copy the compiled binary and static assets
COPY --from=builder /app/gestir .
COPY --from=builder /app/static ./static

# Expose port (default port is 8080)
EXPOSE 8080

# Run the app
CMD ["./gestir"]
