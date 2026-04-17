package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/mikail-tommard/team-manager/libs/json"
	"github.com/mikail-tommard/team-manager/services/team/internal/domain"
	"github.com/mikail-tommard/team-manager/services/team/internal/usecase"
)

type createTeamRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type createTeamResponse struct {
	ID string `json:"id"`
}

type teamResponse struct {
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	CaptainID   string               `json:"captain_id"`
	Members     []teamMemberResponse `json:"members"`
	CreatedAt   string               `json:"created_at"`
}

type teamMemberResponse struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Role   string   `json:"role"`
	Skills []string `json:"skills"`
}

type teamListItemResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	MemberCount int    `json:"member_count"`
	Captain     struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"captain"`
}

type inviteRequest struct {
	UserID string `json:"user_id"`
}

type inviteResponse struct {
	InviteID  string `json:"invite_id"`
	TeamID    string `json:"team_id,omitempty"`
	InviterID string `json:"inviter_id"`
	InviteeID string `json:"invitee_id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at,omitempty"`
}

type leaveResponse struct {
	Status string `json:"status"`
}

func (a *API) CreateTeam(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
		return
	}

	var req createTeamRequest
	if err := json.DecodeJSON(w, r, &req); err != nil {
		json.WriteError(w, http.StatusBadRequest, "invalid json", err.Error())
		return
	}

	id, err := a.service.CreateTeam(r.Context(), userID, req.Name, req.Description)
	if err != nil {
		writeAppError(w, err)
		return
	}

	json.WriteJSON(w, http.StatusCreated, createTeamResponse{ID: strconv.FormatInt(id, 10)})
}

func (a *API) ListTeams(w http.ResponseWriter, r *http.Request) {
	items, err := a.service.ListTeams(r.Context())
	if err != nil {
		writeAppError(w, err)
		return
	}

	resp := make([]teamListItemResponse, 0, len(items))
	for _, item := range items {
		var mapped teamListItemResponse
		mapped.ID = strconv.FormatInt(item.ID, 10)
		mapped.Name = item.Name
		mapped.MemberCount = item.MemberCount
		mapped.Captain.ID = strconv.FormatInt(item.CaptainID, 10)
		mapped.Captain.Name = item.CaptainName
		resp = append(resp, mapped)
	}

	json.WriteJSON(w, http.StatusOK, resp)
}

func (a *API) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamID, err := parseID(r.PathValue("id"))
	if err != nil || teamID <= 0 {
		json.WriteError(w, http.StatusBadRequest, "invalid team id", "invalid team id")
		return
	}

	team, err := a.service.GetTeam(r.Context(), teamID)
	if err != nil {
		writeAppError(w, err)
		return
	}

	json.WriteJSON(w, http.StatusOK, toTeamResponse(team))
}

func (a *API) InviteToTeam(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
		return
	}

	teamID, err := parseID(r.PathValue("id"))
	if err != nil || teamID <= 0 {
		json.WriteError(w, http.StatusBadRequest, "invalid team id", "invalid team id")
		return
	}

	var req inviteRequest
	if err := json.DecodeJSON(w, r, &req); err != nil {
		json.WriteError(w, http.StatusBadRequest, "invalid json", err.Error())
		return
	}

	inviteeID, err := parseID(req.UserID)
	if err != nil || inviteeID <= 0 {
		json.WriteError(w, http.StatusBadRequest, "invalid user id", "invalid user id")
		return
	}

	invite, err := a.service.InviteToTeam(r.Context(), userID, teamID, inviteeID)
	if err != nil {
		writeAppError(w, err)
		return
	}

	json.WriteJSON(w, http.StatusCreated, toInviteResponse(invite))
}

func (a *API) LeaveTeam(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
		return
	}

	teamID, err := parseID(r.PathValue("id"))
	if err != nil || teamID <= 0 {
		json.WriteError(w, http.StatusBadRequest, "invalid team id", "invalid team id")
		return
	}

	if err := a.service.LeaveTeam(r.Context(), userID, teamID); err != nil {
		writeAppError(w, err)
		return
	}

	json.WriteJSON(w, http.StatusOK, leaveResponse{Status: "left"})
}

func (a *API) ListIncomingInvites(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
		return
	}

	invites, err := a.service.ListIncomingInvites(r.Context(), userID)
	if err != nil {
		writeAppError(w, err)
		return
	}

	json.WriteJSON(w, http.StatusOK, toInviteResponses(invites))
}

func (a *API) ListOutgoingInvites(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
		return
	}

	invites, err := a.service.ListOutgoingInvites(r.Context(), userID)
	if err != nil {
		writeAppError(w, err)
		return
	}

	json.WriteJSON(w, http.StatusOK, toInviteResponses(invites))
}

func (a *API) ApproveInvite(w http.ResponseWriter, r *http.Request) {
	a.changeInviteByCaptain(w, r, a.service.ApproveInvite)
}

func (a *API) RejectInvite(w http.ResponseWriter, r *http.Request) {
	a.changeInviteByCaptain(w, r, a.service.RejectInvite)
}

func (a *API) AcceptInvite(w http.ResponseWriter, r *http.Request) {
	a.changeInviteByUser(w, r, a.service.AcceptInvite, true)
}

func (a *API) DeclineInvite(w http.ResponseWriter, r *http.Request) {
	a.changeInviteByUser(w, r, a.service.DeclineInvite, false)
}

func (a *API) changeInviteByCaptain(w http.ResponseWriter, r *http.Request, fn func(context.Context, int64, int64) (*usecase.InviteView, error)) {
	userID, ok := userIDFromContext(r)
	if !ok {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
		return
	}
	inviteID, err := parseID(r.PathValue("id"))
	if err != nil || inviteID <= 0 {
		json.WriteError(w, http.StatusBadRequest, "invalid invite id", "invalid invite id")
		return
	}
	invite, err := fn(r.Context(), userID, inviteID)
	if err != nil {
		writeAppError(w, err)
		return
	}
	json.WriteJSON(w, http.StatusOK, toInviteResponse(invite))
}

func (a *API) changeInviteByUser(w http.ResponseWriter, r *http.Request, fn func(context.Context, int64, int64) (*usecase.InviteView, error), includeTeam bool) {
	userID, ok := userIDFromContext(r)
	if !ok {
		json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
		return
	}
	inviteID, err := parseID(r.PathValue("id"))
	if err != nil || inviteID <= 0 {
		json.WriteError(w, http.StatusBadRequest, "invalid invite id", "invalid invite id")
		return
	}
	invite, err := fn(r.Context(), userID, inviteID)
	if err != nil {
		writeAppError(w, err)
		return
	}
	resp := toInviteResponse(invite)
	if !includeTeam {
		resp.TeamID = ""
	}
	json.WriteJSON(w, http.StatusOK, resp)
}

func toTeamResponse(team *usecase.TeamView) teamResponse {
	resp := teamResponse{
		ID:          strconv.FormatInt(team.ID, 10),
		Name:        team.Name,
		Description: team.Description,
		CaptainID:   strconv.FormatInt(team.CaptainID, 10),
		CreatedAt:   team.CreatedAt,
		Members:     make([]teamMemberResponse, 0, len(team.Members)),
	}

	for _, member := range team.Members {
		resp.Members = append(resp.Members, teamMemberResponse{
			ID:     strconv.FormatInt(member.ID, 10),
			Name:   member.Name,
			Role:   member.Role,
			Skills: member.Skills,
		})
	}

	return resp
}

func toInviteResponses(invites []usecase.InviteView) []inviteResponse {
	resp := make([]inviteResponse, 0, len(invites))
	for _, invite := range invites {
		copied := invite
		resp = append(resp, toInviteResponse(&copied))
	}
	return resp
}

func toInviteResponse(invite *usecase.InviteView) inviteResponse {
	return inviteResponse{
		InviteID:  strconv.FormatInt(invite.InviteID, 10),
		TeamID:    strconv.FormatInt(invite.TeamID, 10),
		InviterID: strconv.FormatInt(invite.InviterID, 10),
		InviteeID: strconv.FormatInt(invite.InviteeID, 10),
		Status:    invite.Status,
		CreatedAt: invite.CreatedAt,
	}
}

func writeAppError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, usecase.ErrTeamNotFound), errors.Is(err, usecase.ErrInviteNotFound), errors.Is(err, usecase.ErrUserNotFound):
		json.WriteError(w, http.StatusNotFound, "not found", err.Error())
	case errors.Is(err, usecase.ErrForbidden):
		json.WriteError(w, http.StatusForbidden, "forbidden", "forbidden")
	case errors.Is(err, usecase.ErrInviteConflict), errors.Is(err, usecase.ErrInviteInvalidState), errors.Is(err, usecase.ErrUserAlreadyHasTeam), errors.Is(err, domain.ErrUserAlreadyInTeam), errors.Is(err, domain.ErrTeamIsFull):
		json.WriteError(w, http.StatusConflict, "conflict", err.Error())
	case errors.Is(err, domain.ErrNameEmpty), errors.Is(err, domain.ErrDescriptionTooLong), errors.Is(err, domain.ErrInvalidUserID), errors.Is(err, domain.ErrInvalidTeamID):
		json.WriteError(w, http.StatusBadRequest, "invalid request", err.Error())
	default:
		json.WriteError(w, http.StatusInternalServerError, "internal server error", "internal server error")
	}
}
