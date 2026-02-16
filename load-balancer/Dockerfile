# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY load-balancer/go.mod ./
COPY load-balancer/ .
RUN go build -o lb main.go

# Final stage
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/lb .
EXPOSE 8080
ENTRYPOINT ["./lb"]
