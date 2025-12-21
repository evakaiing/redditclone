FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /app/server ./cmd/main.go


FROM alpine:latest AS runner
WORKDIR /root/
COPY --from=builder /app/server .
EXPOSE 8080
CMD ["./server"]