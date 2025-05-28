FROM golang:1.19-alpine AS builder

# Set the working directory
WORKDIR /app

# Copy go.mod and go.sum files
COPY go.mod ./

# Download dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o chat-server ./simple_main.go

# Use a small alpine image for the final image
FROM alpine:latest

# Add ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/chat-server .
# Copy any other necessary files like chat_history.log if needed
COPY --from=builder /app/chat_history.log ./chat_history.log

# Expose the port the app runs on
EXPOSE 8080

# Command to run the executable
CMD ["./chat-server"]
