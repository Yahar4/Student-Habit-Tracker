# Билд стадии
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Копируем файлы зависимостей
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main ./cmd/habit-tracker/

FROM alpine:3.20

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/main .

COPY .env .
COPY configs/ ./configs/

# Экспортируем порт
EXPOSE 8080

# Запускаем приложение
CMD ["./main"]
