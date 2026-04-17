package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"

	"github.com/mikail-tommard/team-manager/services/idea/internal/adapters/httpapi"
	"github.com/mikail-tommard/team-manager/services/idea/internal/adapters/repository/postgres"
	"github.com/mikail-tommard/team-manager/services/idea/internal/config"
	"github.com/mikail-tommard/team-manager/services/idea/internal/usecase"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("open postgres: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("ping postgres: %v", err)
	}

	ideaRepo := postgres.NewIdeaRepository(db)
	voteRepo := postgres.NewVoteRepository(db)
	userRepo := postgres.NewUserRepository(db)

	service := usecase.NewService(ideaRepo, voteRepo, userRepo)
	handler := httpapi.NewHandler(service)

	addr := ":" + cfg.HTTPPort
	log.Printf("idea service listening on %s", addr)

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("listen and serve: %v", err)
	}
}
