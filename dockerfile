# Stage 1: Build the Go app
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
# Build the binary
RUN go build -o loadbalancer main.go

# Stage 2: Create a tiny image for production
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/loadbalancer .
# Command to run the app
CMD ["./loadbalancer"] 