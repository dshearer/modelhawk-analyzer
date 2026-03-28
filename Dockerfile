# Frontend build stage
FROM node:22-alpine AS frontend

WORKDIR /app/webapp/frontend
COPY webapp/frontend/package.json webapp/frontend/package-lock.json ./
RUN npm ci
COPY webapp/frontend/ .
RUN npm run build

# Go build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy dependency files first for better layer caching
COPY go.mod go.sum ./
COPY vendor/ vendor/

# Copy source code
COPY . .

# Copy built frontend into the embed location
COPY --from=frontend /app/webapp/frontend/dist webapp/frontend/dist

# Build the application
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/modelhawk-analyzer ./cmd/protoserver

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates \
    && wget -qO /usr/local/bin/grpc_health_probe \
       https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/v0.4.37/grpc_health_probe-linux-amd64 \
    && chmod +x /usr/local/bin/grpc_health_probe

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/modelhawk-analyzer .
COPY --from=builder /app/db/migrations db/migrations

EXPOSE 8080 9090

CMD ["./modelhawk-analyzer"]
