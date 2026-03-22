# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /api ./cmd/api && \
    CGO_ENABLED=0 go build -o /worker ./cmd/worker

FROM alpine:3.19
RUN apk --no-cache add ca-certificates ffmpeg python3 py3-pip && \
    pip3 install --no-cache-dir yt-dlp --break-system-packages
WORKDIR /app

COPY --from=builder /api /app/api
COPY --from=builder /worker /app/worker

EXPOSE 8050
CMD ["/app/api"]
