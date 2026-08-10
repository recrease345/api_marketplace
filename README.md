Событийно-ориентированный микросервисный маркетплейс в миниатюре(mvp), построен по чистой архитектуре. Включает синхронное общение через gRPC, асинхронные распределенные транзакции(сага паттерн) через kafka, и трейсинг через OpenTelemetry и jaeger.

Стек: golang, postgresql, docker/docker-compose, gRPC(protobuf), Apache Kafka(kraft), opentelemerty(jaeger), nginx(api gateway), jwt(auth)

<img width="1292" height="751" alt="2026-08-10_20-33" src="https://github.com/user-attachments/assets/5ba9847e-4239-4049-8bb0-5aa422167cdd" />

```
marketplace_mvp/
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
├── Makefile
├── nginx/
│   └── nginx.conf
├── pkg/
│   ├── auth/
│   ├── config/
│   ├── logger/
│   ├── middleware/
│   ├── postgres/
│   └── tracer/
├── proto/
├── auth/
│   ├── .env
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── domain/
│   │   ├── repository/
│   │   ├── service/
│   │   └── transport/
│   └── migrations/
├── catalog/
│   ├── .env
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── domain/
│   │   ├── repository/
│   │   ├── service/
│   │   └── transport/
│   └── migrations/
├── orders/
│   ├── .env
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── domain/
│   │   ├── repository/
│   │   ├── service/
│   │   ├── transport/
│   │   └── kafka/
│   └── migrations/
└── inventory/
    ├── .env
    ├── cmd/
    │   └── api/
    │       └── main.go
    ├── internal/
    │   ├── config/
    │   ├── domain/
    │   ├── repository/
    │   ├── service/
    │   ├── transport/
    │   └── kafka/
    └── migrations/
```

Запуск:
1) В корне проекта
```
make up
```
2) Накатите миграции(лежат в каждом сервисе) как вам удобно

3) Создание топиков кафки
```
docker exec marketplace_kafka /opt/kafka/bin/kafka-topics.sh --create --topic ProductCreated --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1
docker exec marketplace_kafka /opt/kafka/bin/kafka-topics.sh --create --topic OrderCreated --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1
docker exec marketplace_kafka /opt/kafka/bin/kafka-topics.sh --create --topic OrderStatusChanged --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1
```
Тесты(curl)
1) Регистрация
```
curl -X POST http://localhost:8080/api/v1/auth/register \
-H "Content-Type: application/json" \
-d '{"username":"testuser", "email":"test@test.com", "password":"qwerty123"}'
```
2) Логин
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
-H "Content-Type: application/json" \
-d '{"email":"test@test.com", "password":"qwerty123"}'
```
3) Создание товара
```
curl -X POST http://localhost:8080/api/v1/catalog/products \
-H "Content-Type: application/json" \
-H "Authorization: Bearer ВАШ_ACCESS_ТОКЕН" \
-d '{"name":"Test Product", "price": 10000, "quantity": 3}'
```
4) Создание заказа
```
curl -X POST http://localhost:8080/api/v1/orders/orders \
-H "Content-Type: application/json" \
-H "Authorization: Bearer ВАШ_ACCESS_ТОКЕН" \
-d '{"items":[{"product_id":"ВАШ_PRODUCT_ID", "quantity": 1}]}'
```

JAEGER UI: http://localhost:16686
PGADMIN: http://localhost:5050
