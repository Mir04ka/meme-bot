FROM golang:1.24-bookworm AS builder

WORKDIR /app

RUN apt-get update && \
    apt-get install -y git ca-certificates curl postgresql-client && \
    rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

RUN curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz \
    | tar xz && mv migrate /usr/local/bin/migrate

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o meme-bot ./cmd/bot

