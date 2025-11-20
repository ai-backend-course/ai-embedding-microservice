FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install CA certificates (critical for OpenAI HTTPS)
RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o server .

FROM alpine:latest

# Install CA certificates again in final stage
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
