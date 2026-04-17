package main

import (
	"log"
	"net/http"
	"strings"

	"github.com/mikail-tommard/team-manager/services/gateway/internal/config"
	"github.com/mikail-tommard/team-manager/services/gateway/internal/proxy"
)

func main() {
	cfg := config.New()

	identityProxy := proxy.NewProxy(cfg.IdentityURL)
	teamProxy := proxy.NewProxy(cfg.TeamURL)
	ideaProxy := proxy.NewProxy(cfg.IdeaURL)

	mux := http.NewServeMux()
	mux.Handle("/api/auth/", identityProxy)
	mux.Handle("/api/profile/", identityProxy)
	mux.Handle("/api/participants", identityProxy)
	mux.Handle("/api/teams", teamProxy)
	mux.Handle("/api/teams/", teamProxy)
	mux.Handle("/api/invites/", teamProxy)
	mux.Handle("/api/ideas", ideaProxy)
	mux.Handle("/api/ideas/", ideaProxy)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	addr := cfg.HTTPPort
	if !strings.Contains(addr, ":") {
		addr = ":" + addr
	}

	log.Fatal(http.ListenAndServe(addr, mux))
}
