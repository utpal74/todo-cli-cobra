# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Cache dependencies
COPY go.mod ./
RUN go mod download

# Copy source
COPY . .

# Build static binary
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
RUN go build -ldflags="-s -w" -o /app/my-todos ./cmd

# Runtime stage
FROM alpine:3.18

# Create non-root user
RUN addgroup -S app && adduser -S app -G app
WORKDIR /app

# Copy binary
COPY --from=builder /app/my-todos .

USER app
EXPOSE 8080
ENV PORT=8080

CMD ["./my-todos"]
