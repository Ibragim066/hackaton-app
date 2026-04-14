COMPOSE ?= docker-compose

up:
	@$(COMPOSE) up -d

down:
	@$(COMPOSE) down

build:
	@$(COMPOSE) build

ps:
	@$(COMPOSE) ps

migrate:
	@$(COMPOSE) exec team-manager go run ./cmd/migrate/main.go