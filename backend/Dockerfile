# ---------- Builder ----------
FROM golang:1.26-alpine AS builder

WORKDIR /build

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOPROXY=https://goproxy.cn,direct

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN go build -ldflags="-s -w" -o /out/app ./cmd/api

# ---------- Runtime ----------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone

WORKDIR /app
COPY --from=builder /out/app /app/app
COPY config.example.yaml /app/config.yaml

EXPOSE 8080
ENTRYPOINT ["/app/app"]
