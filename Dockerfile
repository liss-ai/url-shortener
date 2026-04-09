FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /urlshortener ./cmd/urlshortener

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /urlshortener /usr/local/bin/urlshortener

EXPOSE 8080

CMD ["urlshortener"]
