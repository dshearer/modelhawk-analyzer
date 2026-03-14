# Build stage
FROM --platform=linux/amd64 golang:1.26-alpine AS builder

WORKDIR /app

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/protoserver ./cmd/protoserver

# Runtime stage
FROM --platform=linux/amd64 alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/protoserver .
COPY --from=builder /app/db/init.sql db/init.sql

EXPOSE 8080

CMD ["./protoserver"]
