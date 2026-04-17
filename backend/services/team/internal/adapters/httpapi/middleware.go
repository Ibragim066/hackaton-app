package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/mikail-tommard/team-manager/libs/json"
	"github.com/mikail-tommard/team-manager/services/team/internal/adapters/auth"
)

type contextKey string

const claimsContextKey contextKey = "claims"

type middleware func(http.Handler) http.Handler

func (a *API) chain(h http.Handler, middlewares ...middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}

func claimsFromContext(ctx context.Context) (*auth.Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(*auth.Claims)
	return claims, ok
}

func (a *API) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if raw == "" {
			json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
			return
		}

		claims, err := a.authService.ParseAccessToken(raw)
		if err != nil {
			json.WriteError(w, http.StatusUnauthorized, "invalid token", "invalid token")
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsContextKey, claims)))
	})
}

func userIDFromContext(r *http.Request) (int64, bool) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		return 0, false
	}
	return claims.ID, claims.ID > 0
}

func parseID(value string) (int64, error) {
	return strconv.ParseInt(strings.TrimSpace(value), 10, 64)
}
