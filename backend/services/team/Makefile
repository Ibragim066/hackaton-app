DB_DSN=postgres://team-manager:team-manager-pass@postgres:5432/team-manager?sslmode=disable

run:
	@go run cmd/team/main.go

fmt:
	@go fmt ./...

test:
	@go test ./...

migrate-up:
	@goose -dir ./migrations/ postgres "$(DB_DSN)" up

migrate-down:
	@goose -dir ./migrations/ postgres "$(DB_DSN)" down
