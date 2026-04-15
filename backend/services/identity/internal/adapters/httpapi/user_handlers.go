package httpapi

import (
	"errors"
	"net/http"

	"github.com/mikail-tommard/team-manager/libs/json"
	"github.com/mikail-tommard/team-manager/services/identity/internal/domain"
	"github.com/mikail-tommard/team-manager/services/identity/internal/usecase"
)

type registerUserRequest struct {
	Email    string   `json:"email"`
	Password string   `json:"password"`
	Name string `json:"name"`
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

type updateProfileRequest struct {
	Name string `json:"name"`
	Bio string `json:"bio"`
	Skills []string `json:"skills"`
}

type updateProfileResponse struct {
	Name string `json:"name"`
	Bio string `json:"bio"`
	Skills []string `json:"skills"`
}

func writeAppError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, usecase.ErrUserAlreadyExists):
		json.WriteError(w, http.StatusConflict, "user already exists", "user already exists")
	case errors.Is(err, usecase.ErrInvalidCredential):
		json.WriteError(w, http.StatusUnauthorized, "invalid credentials", "invalid credentials")
	case errors.Is(err, usecase.ErrUserNotFound):
		json.WriteError(w, http.StatusNotFound, "user not found", "user not found")
	case errors.Is(err, domain.ErrInvalidEmail),
		errors.Is(err, domain.ErrInvalidPasswordHash),
		errors.Is(err, domain.ErrInvalidRole):
		json.WriteError(w, http.StatusBadRequest, "invalid request", err.Error())
	default:
		json.WriteError(w, http.StatusInternalServerError, "internal server error", "internal server error")
	}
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
			Name: req.Name,
			Skills: []string{},
		},
	})
	if err != nil {
		writeAppError(w, err)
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
		writeAppError(w, err)
		return
	}

	json.WriteJSON(w, http.StatusOK, loginResponse{
		Token: token,
	})
}

func (a *API) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
		return
	}

	userID := claims.ID

	var req updateProfileRequest

	if err := json.DecodeJSON(w, r, &req); err != nil {
		json.WriteError(w, http.StatusBadRequest, "invalid json", err.Error())
		return
	}

	u, err := a.svc.UpdateProfile(r.Context(), userID, usecase.UpdateProfileInput{
		Name: req.Name,
		Bio: req.Bio,
		Skills: req.Skills,
	})
	if err != nil {
		writeAppError(w, err)
		return
	}

	json.WriteJSON(w, http.StatusOK, updateProfileResponse{
		Name: u.Name,
		Bio: u.Bio,
		Skills: u.Skills,
	})
}

func (a *API) GetProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
		return
	}

	userID := claims.ID

	user, err := a.svc.GetProfile(r.Context(), userID)
	if err != nil {
		writeAppError(w, err)
		return
	}

	json.WriteJSON(w, http.StatusOK, updateProfileResponse{
		Name: user.Name,
		Bio: user.Bio,
		Skills: user.Skills,
	})
}
