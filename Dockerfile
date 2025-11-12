# Build stage: собираем сервер и устанавливаем goose CLI
FROM golang:1.21-alpine AS builder
WORKDIR /src

# Нужны git и ca-certificates для загрузки модулей
RUN apk add --no-cache git ca-certificates

# Загрузим зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходники
COPY . .

# Установим goose CLI в /go/bin (GOBIN)
RUN go install github.com/pressly/goose/v3/cmd/goose@v3.26.0

# Собираем статический бинарь сервера
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./internal


FROM alpine:3.18
# Установим netcat и ca-certificates, нужны для ожидания БД и HTTPS
RUN apk add --no-cache ca-certificates bash netcat-openbsd
WORKDIR /app

# Копируем бинарь и goose 
COPY --from=builder /app/server /usr/local/bin/server
COPY --from=builder /go/bin/goose /usr/local/bin/goose

# Копируем миграции в образ 
COPY db/migrations /app/db/migrations


EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]