package httpapi

import (
	"net/http"

	"github.com/mikail-tommard/team-manager/services/identity/internal/adapters/token"
	"github.com/mikail-tommard/team-manager/services/identity/internal/usecase"
)

type API struct {
	svc *usecase.Service
	jwt *token.Service
}

func New(svc *usecase.Service, jwt *token.Service) *API {
	return &API{
		svc: svc,
		jwt: jwt,
	}
}

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/auth/register", a.Register)
	mux.HandleFunc("POST /api/auth/login", a.Login)

	return mux
}
