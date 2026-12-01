
.PHONY: all build up down restart logs ps stop clean
.PHONY: migrate-up migrate-down migrate-down-all migrate-version

# Docker Compose
COMPOSE = docker compose

# Полный запуск проекта
all: build up migrate-up

# Сборка Docker-образов
build:
	$(COMPOSE) build

# Запуск контейнеров
up:
	$(COMPOSE) up -d

# Остановка контейнеров
stop:
	$(COMPOSE) stop

# Остановка и удаление контейнеров
down:
	$(COMPOSE) down


# Перезапуск контейнеров
restart:
	$(COMPOSE) restart

# Просмотр логов
logs:
	$(COMPOSE) logs -f

# Список контейнеров
ps:
	$(COMPOSE) ps -a

# Удаление контейнеров и образов проекта
clean:
	$(COMPOSE) down --rmi local

# Применение всех доступных миграций
migrate-up:
	$(COMPOSE) run --rm migrate up

# Откат последней миграции
migrate-down:
	$(COMPOSE) run --rm migrate down 1

# Откат всех миграций
migrate-down-all:
	$(COMPOSE) run --rm migrate down -all

# Текущая версия миграций
migrate-version:
	$(COMPOSE) run --rm migrate version

migrate-force:
	$(COMPOSE) run --rm migrate force 1
