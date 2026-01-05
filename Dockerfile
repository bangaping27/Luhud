# ---------- Build stage ----------
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the Go app
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o luhud ./cmd/luhud/main.go

# ---------- Run stage ----------
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy binary
COPY --from=builder /app/luhud .

# Copy templates
COPY --from=builder /app/web/templates ./web/templates

EXPOSE 8080

CMD ["./luhud"]
