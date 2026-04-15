package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/mikail-tommard/team-manager/libs/json"
	"github.com/mikail-tommard/team-manager/services/identity/internal/adapters/token"
	"github.com/mikail-tommard/team-manager/services/identity/internal/domain"
)

var ErrExpiredToken = errors.New("token expired")

type middleware func(http.Handler) http.Handler

func (a *API) chain(h http.Handler, m ...middleware) http.Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

type ctxKey string

const claimsKey ctxKey = "claims"

func ClaimsFromContext(ctx context.Context) (*token.Claims, bool) {
	v := ctx.Value(claimsKey)
	if v == nil {
		return nil, false
	}
	c, ok := v.(*token.Claims)
	return c, ok
}

func (a *API) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenStr := ""
		authz := r.Header.Get("Authorization")
		if strings.HasPrefix(authz, "Bearer ") {
			tokenStr = strings.TrimPrefix(authz, "Bearer ")
		} else if c, err := r.Cookie("access_token"); err == nil {
			tokenStr = c.Value
		}

		if tokenStr == "" {
			json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
			return
		}

		claims, err := a.jwt.ParseToken(tokenStr)
		if err != nil {
			if err == ErrExpiredToken {
				json.WriteError(w, http.StatusUnauthorized, "token expired", err.Error())
				return
			}
			json.WriteError(w, http.StatusUnauthorized, "invalid token", err.Error())
			return
		}

		ctx := context.WithValue(r.Context(), claimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *API) requireRole(need domain.Role) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
				return
			}
			if domain.Role(claims.Role) != need {
				json.WriteError(w, http.StatusForbidden, "forbidden", "forbidden")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (a *API) requireAnyRole(roles ...domain.Role) middleware {
	allowed := make(map[domain.Role]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				json.WriteError(w, http.StatusUnauthorized, "unauthorized", "token is required")
				return
			}

			if _, ok := allowed[domain.Role(claims.Role)]; !ok {
				json.WriteError(w, http.StatusForbidden, "forbidden", "forbidden")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}