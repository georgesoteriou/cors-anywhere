# Stage 1: Build the Go binary
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go build -o cors-proxy main.go

# Stage 2: Create the minimal runner image
FROM alpine:latest
WORKDIR /root/
# Copy the compiled binary from the builder stage
COPY --from=builder /app/cors-proxy .
EXPOSE 8080
CMD ["./cors-proxy"]
