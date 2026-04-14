DB_DSN=postgres:team-manager:team-manager-pass@postgres:5432/postgres-team-manager?sslmode=disable

fmt:
	@go fmt ./...

migrate-up:
	goose -dir ./migrations/ postgres "$(DB_DSN)" up

migrate-down:
	goose -dir ./migrations/ postgres "$(DB_DSN)" down