COMPOSE ?= docker-compose

up:
	@$(COMPOSE) up -d

down:
	@$(COMPOSE) down

build:
	@$(COMPOSE) build

restart:
	@$(COMPOSE) down
	@$(COMPOSE) up -d

ps:
	@$(COMPOSE) ps

migrate:
	@$(COMPOSE) exec identity make migrate-up