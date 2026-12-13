# 生产镜像：编译阶段与运行阶段分离
FROM golang:1.27.5-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o server ./cmd/server

FROM alpine:3.21

RUN apk --no-cache add ca-certificates tzdata \
    && addgroup -S app && adduser -S -G app app

WORKDIR /app
COPY --from=builder /app/server ./server
COPY config/config.docker.yaml ./config/config.yaml
RUN mkdir -p uploads && chown -R app:app /app

USER app
EXPOSE 8080
ENTRYPOINT ["./server"]
