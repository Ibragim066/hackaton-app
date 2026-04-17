package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/mikail-tommard/team-manager/services/identity/internal/adapters/httpapi"
	"github.com/mikail-tommard/team-manager/services/identity/internal/adapters/repository"
	"github.com/mikail-tommard/team-manager/services/identity/internal/adapters/security"
	"github.com/mikail-tommard/team-manager/services/identity/internal/adapters/token"
	"github.com/mikail-tommard/team-manager/services/identity/internal/config"
	"github.com/mikail-tommard/team-manager/services/identity/internal/usecase"

	_ "github.com/lib/pq"
)

func main() {
	cfg := config.NewConfig()

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	jwt, err := token.NewServiceJWT(token.Config{
		Secret:     []byte(cfg.JWTSecret),
		AccessTTL:  cfg.JWTAccessTTL,
		RefreshTTL: cfg.JWTRefreshTTL,
		Issuer:     cfg.JWTIssuer,
	})
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewUserRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	hash := security.NewBcryptHasher(10)

	svc := usecase.NewIdentityService(repo, refreshRepo, hash, jwt)

	mux := httpapi.New(svc, jwt)

	addr := cfg.HttpPort
	if !strings.Contains(addr, ":") {
		addr = ":" + addr
	}

	log.Fatal(http.ListenAndServe(addr, mux.Routes()))
}
