FROM golang:1.26.5-alpine3.24 AS builder

WORKDIR /app

# Копируем только файлы зависимостей (кэширование слоев)
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь остальной код
COPY . .

# Принимаем имя сервиса (например, catalog, orders) как аргумент сборки
ARG SERVICE_NAME

# Собираем бинарник. 
# -o указывает куда положить результат
# ./${SERVICE_NAME}/cmd/api — путь к main.go нужного сервиса
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server ./${SERVICE_NAME}/cmd/api


FROM alpine:3.23.5

# сертификаты
RUN apk --no-cache add ca-certificates

WORKDIR /app

# копия бинарника из этапа сборки
COPY --from=builder /app/bin/server /app/server

# запуск
CMD ["/app/server"]