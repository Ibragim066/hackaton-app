package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mikail-tommard/team-manager/libs/json"
	"github.com/mikail-tommard/team-manager/services/identity/internal/adapters/token"
	"github.com/mikail-tommard/team-manager/services/identity/internal/domain"
	"github.com/mikail-tommard/team-manager/services/identity/internal/usecase"
)

type registerUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type registerUserResponse struct {
	ID int64 `json:"id"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token       string `json:"token"`
	AccessToken string `json:"access_token"`
}

type updateProfileRequest struct {
	Name           string   `json:"name"`
	Bio            string   `json:"bio"`
	TeamRole       *string  `json:"team_role"`
	Skills         []string `json:"skills"`
	LookingForTeam bool     `json:"looking_for_team"`
}

type profileResponse struct {
	ID             string           `json:"id"`
	Email          string           `json:"email"`
	Name           string           `json:"name"`
	Bio            string           `json:"bio"`
	TeamRole       *domain.TeamRole `json:"team_role"`
	SystemRole     domain.Role      `json:"system_role"`
	Skills         []string         `json:"skills"`
	LookingForTeam bool             `json:"looking_for_team"`
	TeamID         *string          `json:"team_id"`
	IsOrganizer    bool             `json:"is_organizer"`
	CreatedAt      string           `json:"created_at"`
}

func writeAppError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, usecase.ErrUserAlreadyExists):
		json.WriteError(w, http.StatusConflict, "user already exists", "user already exists")
	case errors.Is(err, usecase.ErrInvalidCredential):
		json.WriteError(w, http.StatusUnauthorized, "invalid credentials", "invalid credentials")
	case errors.Is(err, usecase.ErrInvalidRefresh):
		json.WriteError(w, http.StatusUnauthorized, "invalid refresh token", "invalid refresh token")
	case errors.Is(err, usecase.ErrUserNotFound):
		json.WriteError(w, http.StatusNotFound, "user not found", "user not found")
	case errors.Is(err, token.ErrInvalidToken):
		json.WriteError(w, http.StatusUnauthorized, "invalid token", "invalid token")
	case errors.Is(err, token.ErrExpiredToken):
		json.WriteError(w, http.StatusUnauthorized, "token expired", "token expired")
	case errors.Is(err, domain.ErrInvalidEmail),
		errors.Is(err, domain.ErrInvalidName),
		errors.Is(err, domain.ErrInvalidPasswordHash),
		errors.Is(err, domain.ErrInvalidRole),
		errors.Is(err, domain.ErrInvalidTeamRole),
		errors.Is(err, domain.ErrTooManySkills):
		json.WriteError(w, http.StatusBadRequest, "invalid request", err.Error())
	default:
		json.WriteError(w, http.StatusInternalServerError, "internal server error", "internal server error")
	}
}

func profileToResponse(user *domain.User) profileResponse {
	var teamID *string
	if user.TeamID() != nil {
		value := strconv.FormatInt(*user.TeamID(), 10)
		teamID = &value
	}

	return profileResponse{
		ID:             strconv.FormatInt(user.ID(), 10),
		Email:          user.Email(),
		Name:           user.Profile().Name,
		Bio:            user.Profile().Bio,
		TeamRole:       user.Profile().TeamRole,
		SystemRole:     user.Role(),
		Skills:         user.Profile().Skills,
		LookingForTeam: user.Profile().LookingForTeam,
		TeamID:         teamID,
		IsOrganizer:    user.Role() == domain.OrganizerRole,
		CreatedAt:      user.CreatedAt().Format(time.RFC3339),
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
			Name:           req.Name,
			Skills:         []string{},
			LookingForTeam: true,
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

	tokens, err := a.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		writeAppError(w, err)
		return
	}

	setRefreshCookie(w, tokens.RefreshToken, tokens.RefreshExpiresAt)
	json.WriteJSON(w, http.StatusOK, loginResponse{
		Token:       tokens.AccessToken,
		AccessToken: tokens.AccessToken,
	})
}

func (a *API) Refresh(w http.ResponseWriter, r *http.Request) {
	refreshCookie, err := r.Cookie("refresh_token")
	if err != nil || strings.TrimSpace(refreshCookie.Value) == "" {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized", "refresh token is required")
		return
	}

	tokens, err := a.svc.Refresh(r.Context(), refreshCookie.Value)
	if err != nil {
		writeAppError(w, err)
		return
	}

	setRefreshCookie(w, tokens.RefreshToken, tokens.RefreshExpiresAt)
	json.WriteJSON(w, http.StatusOK, loginResponse{
		Token:       tokens.AccessToken,
		AccessToken: tokens.AccessToken,
	})
}

func (a *API) Logout(w http.ResponseWriter, r *http.Request) {
	refreshCookie, err := r.Cookie("refresh_token")
	if err == nil {
		_ = a.svc.Logout(r.Context(), refreshCookie.Value)
	}

	clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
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

	var teamRole *domain.TeamRole
	if req.TeamRole != nil {
		value := domain.TeamRole(*req.TeamRole)
		teamRole = &value
	}

	u, err := a.svc.UpdateProfile(r.Context(), userID, usecase.UpdateProfileInput{
		Name:           req.Name,
		Bio:            req.Bio,
		TeamRole:       teamRole,
		Skills:         req.Skills,
		LookingForTeam: req.LookingForTeam,
	})
	if err != nil {
		writeAppError(w, err)
		return
	}

	json.WriteJSON(w, http.StatusOK, profileToResponse(u))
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

	json.WriteJSON(w, http.StatusOK, profileToResponse(user))
}

func (a *API) ListParticipants(w http.ResponseWriter, r *http.Request) {
	filter := usecase.ListParticipantsFilter{
		Skill: strings.TrimSpace(r.URL.Query().Get("skill")),
	}

	if rawRole := strings.TrimSpace(r.URL.Query().Get("role")); rawRole != "" {
		role := domain.TeamRole(rawRole)
		filter.TeamRole = &role
	}

	if rawLooking := strings.TrimSpace(r.URL.Query().Get("looking")); rawLooking != "" {
		looking := rawLooking == "true"
		filter.LookingForTeam = &looking
	}

	users, err := a.svc.ListParticipants(r.Context(), filter)
	if err != nil {
		writeAppError(w, err)
		return
	}

	resp := make([]profileResponse, 0, len(users))
	for _, user := range users {
		resp = append(resp, profileToResponse(user))
	}

	json.WriteJSON(w, http.StatusOK, resp)
}

func setRefreshCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
	})
}

func clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	})
}
