# --- BUILD STAGE ---
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# FIX: Run tidy to ensure go.mod and go.sum are in sync with the code
RUN go mod tidy

# Build the unified binary
RUN go build -o /app/sociomile-app ./cmd/server

# --- API TARGET ---
FROM alpine:latest AS api
WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/sociomile-app ./api
COPY .env.example .env 
EXPOSE 8080
CMD ["./api"]

# --- WORKER TARGET ---
FROM alpine:latest AS worker
WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/sociomile-app ./worker
CMD ["./worker"]