include .env
export 

up:
	@echo "Запуск всей инфраструктуры приложения"
	docker-compose up -d --build

down:
	@echo "Остановка всей инфры"
	docker-compose down

run-services:
	go run ./inventory/cmd/api
	go run ./orders/cmd/api
	go run ./auth/cmd/api
	go run ./catalog/cmd/api
