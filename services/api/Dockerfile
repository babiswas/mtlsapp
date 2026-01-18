# --------------------------
# 1️⃣ Build stage
# --------------------------
FROM golang:1.24.3-alpine AS builder

RUN apk add --no-cache git curl

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o api main.go

# --------------------------
# 2️⃣ Final lightweight image
# --------------------------
FROM alpine:3.18

RUN apk add --no-cache git curl

VOLUME /certs

COPY --from=builder /app/api /usr/local/bin/api

WORKDIR /app

EXPOSE 8080

CMD ["api"]
