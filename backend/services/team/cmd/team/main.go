package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strings"

	_ "github.com/lib/pq"

	"github.com/mikail-tommard/team-manager/services/team/internal/adapters/auth"
	"github.com/mikail-tommard/team-manager/services/team/internal/adapters/httpapi"
	"github.com/mikail-tommard/team-manager/services/team/internal/adapters/repository"
	"github.com/mikail-tommard/team-manager/services/team/internal/config"
	"github.com/mikail-tommard/team-manager/services/team/internal/usecase"
)

func main() {
	cfg := config.New()

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	repo := repository.New(db)
	service := usecase.NewService(repo)
	authService := auth.New(cfg.JWTSecret)
	api := httpapi.New(service, authService)

	addr := cfg.HTTPPort
	if !strings.Contains(addr, ":") {
		addr = ":" + addr
	}

	log.Fatal(http.ListenAndServe(addr, api.Routes()))
}
