# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY control-plane/go.mod ./
COPY control-plane/ .
RUN go build -o cp main.go

# Final stage
# Use node alpine as it already has node installed
FROM node:24-alpine
WORKDIR /app
# Copy the CP binary from builder
COPY --from=builder /app/cp .
# Copy the server.js so the CP can spawn it
COPY test-servers/server.js ./server.js

# Environment variables
ENV NODE_SERVER_PATH=/app/server.js
ENV CONTROL_PLANE_URL=http://localhost:8888
ENV INSTANCE_HOST=control-plane

EXPOSE 8888
# Port range for nodes
EXPOSE 9000-9100

ENTRYPOINT ["./cp"]
