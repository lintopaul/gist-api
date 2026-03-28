FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY . .

RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server

FROM alpine:3.20

RUN adduser -D -g '' appuser
USER appuser

WORKDIR /home/appuser
COPY --from=builder /server ./server

EXPOSE 8080

CMD ["./server"]