DB_DSN=postgres://team-manager:team-manager-pass@postgres:5432/team-manager?sslmode=disable

run:
	@go run cmd/identity/main.go

fmt:
	@go fmt ./...

migrate-up:
	goose -dir ./migrations/ postgres "$(DB_DSN)" up

migrate-down:
	goose -dir ./migrations/ postgres "$(DB_DSN)" down