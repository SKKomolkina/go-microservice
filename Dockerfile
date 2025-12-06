# --- Этап 1: Сборка (Build Stage) ---
FROM golang:1.24-alpine AS builder

# Установка зависимостей
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Сборка финального бинарного файла 'go-microservice'
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o go-microservice .

FROM alpine:latest

# Установка сертификатов для HTTPS запросов
RUN apk --no-cache add ca-certificates

# Устанавливаем рабочую директорию
WORKDIR /root/

# Копируем только скомпилированный бинарный файл из этапа 'builder'
COPY --from=builder /app/go-microservice .

# Открытие порта 8080
EXPOSE 8080

CMD ["./go-microservice"]