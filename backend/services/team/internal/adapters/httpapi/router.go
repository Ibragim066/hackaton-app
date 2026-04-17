package httpapi

import (
	"net/http"

	"github.com/mikail-tommard/team-manager/services/team/internal/adapters/auth"
	"github.com/mikail-tommard/team-manager/services/team/internal/usecase"
)

type API struct {
	service     *usecase.Service
	authService *auth.Service
}

func New(service *usecase.Service, authService *auth.Service) *API {
	return &API{
		service:     service,
		authService: authService,
	}
}

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/teams", a.ListTeams)
	mux.HandleFunc("GET /api/teams/{id}", a.GetTeam)
	mux.Handle("POST /api/teams", a.chain(http.HandlerFunc(a.CreateTeam), a.auth))
	mux.Handle("POST /api/teams/{id}/invite", a.chain(http.HandlerFunc(a.InviteToTeam), a.auth))
	mux.Handle("POST /api/teams/{id}/leave", a.chain(http.HandlerFunc(a.LeaveTeam), a.auth))

	mux.Handle("GET /api/invites/incoming", a.chain(http.HandlerFunc(a.ListIncomingInvites), a.auth))
	mux.Handle("GET /api/invites/outgoing", a.chain(http.HandlerFunc(a.ListOutgoingInvites), a.auth))
	mux.Handle("POST /api/invites/{id}/approve", a.chain(http.HandlerFunc(a.ApproveInvite), a.auth))
	mux.Handle("POST /api/invites/{id}/reject", a.chain(http.HandlerFunc(a.RejectInvite), a.auth))
	mux.Handle("POST /api/invites/{id}/accept", a.chain(http.HandlerFunc(a.AcceptInvite), a.auth))
	mux.Handle("POST /api/invites/{id}/decline", a.chain(http.HandlerFunc(a.DeclineInvite), a.auth))

	return mux
}
