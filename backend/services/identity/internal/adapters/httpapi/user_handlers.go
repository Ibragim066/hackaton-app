package httpapi

import (
	"net/http"

	"github.com/mikail-tommard/team-manager/libs/json"
	"github.com/mikail-tommard/team-manager/services/identity/internal/domain"
	"github.com/mikail-tommard/team-manager/services/identity/internal/usecase"
)

type registerUserRequest struct {
	Email    string   `json:"email"`
	Password string   `json:"password"`
}

type registerUserResponse struct {
	ID int64 `json:"id"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

func (a *API) Register(w http.ResponseWriter, r *http.Request) {
	var req registerUserRequest

	if err := json.DecodeJSON(w, r, &req); err != nil {
		json.WriteError(w, http.StatusBadRequest, "invalid json", err.Error())
		return
	}

	id, err := a.svc.Register(r.Context(), usecase.RegisterUser{
		Email:    req.Email,
		Password: req.Password,
		Role:     domain.ParticipantRole,
		Profile: domain.Profile{
			Skills: []string{},
		},
	})
	if err != nil {
		json.WriteError(w, http.StatusInternalServerError, "internal server error", err.Error())
		return
	}

	json.WriteJSON(w, http.StatusCreated, registerUserResponse{
		ID: id,
	})
}

func (a *API) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest

	if err := json.DecodeJSON(w, r, &req); err != nil {
		json.WriteError(w, http.StatusBadRequest, "invalid json", err.Error())
		return
	}

	token, err := a.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		json.WriteError(w, http.StatusInternalServerError, "internal server error", err.Error())
		return
	}

	json.WriteJSON(w, http.StatusOK, loginResponse{
		Token: token,
	})
}
