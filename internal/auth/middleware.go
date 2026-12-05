package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/programmer-bell/go-monolith/internal/httpx"
)

type userContextKey int

const userKey userContextKey = 1

func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userKey).(User)
	return u, ok
}

func Middleware(repo Repository, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			httpx.Error(w, http.StatusUnauthorized, "authentication required", httpx.CodeUnauthenticated)
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		u, err := repo.UserByToken(r.Context(), token)
		if err != nil {
			httpx.Error(w, http.StatusUnauthorized, "authentication required", httpx.CodeUnauthenticated)
			return
		}
		ctx := context.WithValue(r.Context(), userKey, u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
