COMPOSE ?= docker-compose

run:
	@$(COMPOSE) up -d --build
	@$(MAKE) migrate
	@$(MAKE) ps

up:
	@$(COMPOSE) up -d

down:
	@$(COMPOSE) down

build:
	@$(COMPOSE) build

logs:
	@$(COMPOSE) logs --tail=200

restart:
	@$(COMPOSE) down
	@$(MAKE) run

ps:
	@$(COMPOSE) ps

migrate:
	@$(COMPOSE) exec identity make migrate-up
	@$(COMPOSE) exec team make migrate-up
	@$(COMPOSE) exec idea make migrate-up
