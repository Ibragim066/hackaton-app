package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/mikail-tommard/team-manager/services/idea/internal/domain"
	"github.com/mikail-tommard/team-manager/services/idea/internal/usecase"
)

type Handler struct {
	service *usecase.Service
	mux     *http.ServeMux
}

func NewHandler(service *usecase.Service) *Handler {
	h := &Handler{
		service: service,
		mux:     http.NewServeMux(),
	}

	h.registerRoutes()

	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) registerRoutes() {
	h.mux.HandleFunc("/api/ideas", h.handleIdeas)
	h.mux.HandleFunc("/api/ideas/top", h.handleTopIdeas)
	h.mux.HandleFunc("/api/ideas/", h.handleIdeaByID)
}

func (h *Handler) handleIdeas(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createIdea(w, r)
	case http.MethodGet:
		h.listIdeas(w, r)
	default:
		writeMethodNotAllowed(w)
	}
}

func (h *Handler) handleTopIdeas(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}

	limit := 5
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid limit"})
			return
		}
		limit = parsed
	}

	items, err := h.service.TopIdeas(r.Context(), limit)
	if err != nil {
		writeAppError(w, err)
		return
	}

	resp := make([]IdeaResponse, 0, len(items))
	for _, item := range items {
		resp = append(resp, IdeaResponse{
			ID:          item.IdeaID,
			Title:       item.Title,
			Description: item.Description,
			AuthorID:    item.AuthorID,
			Author: &AuthorResponse{
				ID:   item.AuthorID,
				Name: item.AuthorName,
			},
			Status:     item.Status,
			AvgScore:   item.AvgScore,
			VotesCount: item.VotesCount,
		})
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) handleIdeaByID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/ideas/")
	path = strings.Trim(path, "/")
	if path == "" {
		writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "not found"})
		return
	}

	parts := strings.Split(path, "/")
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid idea id"})
		return
	}

	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			h.getIdeaByID(w, r, id)
		case http.MethodPut:
			h.updateIdea(w, r, id)
		case http.MethodPatch:
			h.updateIdea(w, r, id)
		default:
			writeMethodNotAllowed(w)
		}
		return
	}

	if len(parts) == 2 {
		switch parts[1] {
		case "status":
			if r.Method != http.MethodPatch {
				writeMethodNotAllowed(w)
				return
			}
			h.changeIdeaStatus(w, r, id)
			return

		case "vote":
			if r.Method != http.MethodPost {
				writeMethodNotAllowed(w)
				return
			}
			h.voteIdea(w, r, id)
			return
		}
	}

	writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "not found"})
}

func (h *Handler) getIdeaByID(w http.ResponseWriter, r *http.Request, ideaID int64) {
	ideas, err := h.service.ListIdeaRatings(r.Context(), nil)
	if err != nil {
		writeAppError(w, err)
		return
	}

	for _, idea := range ideas {
		if idea.IdeaID != ideaID {
			continue
		}

		writeJSON(w, http.StatusOK, IdeaResponse{
			ID:          idea.IdeaID,
			Title:       idea.Title,
			Description: idea.Description,
			AuthorID:    idea.AuthorID,
			Author: &AuthorResponse{
				ID:   idea.AuthorID,
				Name: idea.AuthorName,
			},
			Status:     idea.Status,
			AvgScore:   idea.AvgScore,
			VotesCount: idea.VotesCount,
		})
		return
	}

	writeJSON(w, http.StatusNotFound, ErrorResponse{Error: domain.ErrIdeaNotFound.Error()})
}

func (h *Handler) createIdea(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDFromRequest(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
		return
	}

	var req CreateIdeaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid json"})
		return
	}

	idea, err := h.service.CreateIdea(r.Context(), userID, req.Title, req.Description)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, IdeaResponse{
		ID:          idea.ID(),
		Title:       idea.Title(),
		Description: idea.Description(),
		AuthorID:    idea.AuthorID(),
		Status:      string(idea.Status()),
	})
}

func (h *Handler) updateIdea(w http.ResponseWriter, r *http.Request, ideaID int64) {
	userID, err := userIDFromRequest(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
		return
	}

	var req UpdateIdeaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid json"})
		return
	}

	idea, err := h.service.UpdateIdea(r.Context(), userID, ideaID, req.Title, req.Description)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, IdeaResponse{
		ID:          idea.ID(),
		Title:       idea.Title(),
		Description: idea.Description(),
		AuthorID:    idea.AuthorID(),
		Status:      string(idea.Status()),
	})
}

func (h *Handler) changeIdeaStatus(w http.ResponseWriter, r *http.Request, ideaID int64) {
	userID, err := userIDFromRequest(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
		return
	}

	var req ChangeIdeaStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid json"})
		return
	}

	next := domain.IdeaStatus(strings.TrimSpace(req.Status))
	if !isValidIdeaStatus(next) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid idea status"})
		return
	}

	idea, err := h.service.ChangeIdeaStatus(r.Context(), userID, ideaID, next)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, IdeaResponse{
		ID:          idea.ID(),
		Title:       idea.Title(),
		Description: idea.Description(),
		AuthorID:    idea.AuthorID(),
		Status:      string(idea.Status()),
	})
}

func (h *Handler) listIdeas(w http.ResponseWriter, r *http.Request) {
	var statusPtr *domain.IdeaStatus
	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		status := domain.IdeaStatus(raw)
		if !isValidIdeaStatus(status) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid idea status"})
			return
		}
		statusPtr = &status
	}

	items, err := h.service.ListIdeaRatings(r.Context(), statusPtr)
	if err != nil {
		writeAppError(w, err)
		return
	}

	resp := make([]IdeaResponse, 0, len(items))
	for _, idea := range items {
		resp = append(resp, IdeaResponse{
			ID:          idea.IdeaID,
			Title:       idea.Title,
			Description: idea.Description,
			AuthorID:    idea.AuthorID,
			Author: &AuthorResponse{
				ID:   idea.AuthorID,
				Name: idea.AuthorName,
			},
			Status:     idea.Status,
			AvgScore:   idea.AvgScore,
			VotesCount: idea.VotesCount,
		})
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) voteIdea(w http.ResponseWriter, r *http.Request, ideaID int64) {
	userID, err := userIDFromRequest(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
		return
	}

	var req VoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid json"})
		return
	}

	avg, count, err := h.service.Vote(r.Context(), userID, ideaID, req.Score)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, VoteResponse{
		IdeaID:     ideaID,
		AvgScore:   avg,
		VotesCount: count,
	})
}

func userIDFromRequest(r *http.Request) (int64, error) {
	raw := strings.TrimSpace(r.Header.Get("X-User-ID"))
	if raw == "" {
		return 0, errors.New("missing X-User-ID header")
	}

	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid X-User-ID header")
	}

	return id, nil
}

func writeAppError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrIdeaNotFound):
		writeJSON(w, http.StatusNotFound, ErrorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrIdeaTitleRequired),
		errors.Is(err, domain.ErrIdeaDescriptionRequired),
		errors.Is(err, domain.ErrInvalidVoteScore),
		errors.Is(err, domain.ErrInvalidIdeaStatusTransition):
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrForbiddenIdeaEdit),
		errors.Is(err, domain.ErrForbiddenIdeaStatusChange),
		errors.Is(err, domain.ErrSelfVoteForbidden):
		writeJSON(w, http.StatusForbidden, ErrorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrIdeaNotDraft),
		errors.Is(err, domain.ErrIdeaNotVoting):
		writeJSON(w, http.StatusConflict, ErrorResponse{Error: err.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
	}
}

func writeMethodNotAllowed(w http.ResponseWriter) {
	writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func isValidIdeaStatus(status domain.IdeaStatus) bool {
	switch status {
	case domain.StatusDraft, domain.StatusVoting, domain.StatusApproved, domain.StatusInProgress:
		return true
	default:
		return false
	}
}
