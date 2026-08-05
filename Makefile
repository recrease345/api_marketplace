include .env
export 

up:
	@echo "Запуск всей инфраструктуры приложения"
	docker-compose up -d --build

down:
	@echo "Остановка всей инфры"
	docker-compose down


