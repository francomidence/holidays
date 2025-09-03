# Common builder stage for both dev and prod
FROM golang:1.24-alpine AS builder

# Install dependencies
RUN apk add --no-cache git ca-certificates

# Install Air for dev hot reloading
RUN go install github.com/air-verse/air@latest

# Set working directory
WORKDIR /app

# Copy and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o holidays

# Prod stage: Slim runtime without Go
FROM alpine:3.20 AS prod

# Install runtime deps
RUN apk add --no-cache ca-certificates

# Create non-root user
RUN addgroup -g 1001 appgroup && adduser -u 1001 -G appgroup -S appuser
USER appuser

# Set working directory
WORKDIR /app

# Copy binary
COPY --from=builder /app/holidays .

# Expose port
ENV PORT=8080
EXPOSE $PORT

# Healthcheck (implement /health in your app or remove)
HEALTHCHECK --interval=30s --timeout=3s CMD wget --quiet --tries=1 --spider http://localhost:${PORT}/health || exit 1

# Default command
CMD ["./holidays"]

# Dev stage: Runtime with Go for Air rebuilding
FROM golang:1.24-alpine AS dev

# Install runtime deps
RUN apk add --no-cache ca-certificates git

# Create non-root user
RUN addgroup -g 1001 appgroup && adduser -u 1001 -G appgroup -S appuser
USER appuser

# Set working directory
WORKDIR /app

# Copy binary, Air, and config
COPY --from=builder /app/holidays .
COPY --from=builder /go/bin/air /usr/local/bin/air
COPY --from=builder /app/.air.toml .

# Expose port
ENV PORT=8080
EXPOSE $PORT
 
# Healthcheck (implement /health in your app or remove)
HEALTHCHECK --interval=7s --timeout=5s CMD wget --quiet --tries=1 --spider http://localhost:${PORT}/health || exit 1

# Default command (overridden in compose for Air)
CMD ["./holidays"]