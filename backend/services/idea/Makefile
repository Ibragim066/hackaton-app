run:
	@go run cmd/idea/main.go

fmt:
	@go fmt ./...

test:
	@go test ./...

migrate-up:
	@goose -dir ./migrations/ postgres "$${IDEA_POSTGRES_DSN}" up

migrate-down:
	@goose -dir ./migrations/ postgres "$${IDEA_POSTGRES_DSN}" down
