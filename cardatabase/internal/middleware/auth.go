package middleware

import (
	"cardatabase/internal/auth"
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type ctxKey string

const (
	UsernameKey ctxKey = "username"
	RoleKey     ctxKey = "role"
)

func unauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func AuthenticationFilter(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if (r.Method == http.MethodPost && (r.URL.Path == "/login" || r.URL.Path == "/register")) ||
				r.Method == http.MethodOptions ||
				strings.HasPrefix(r.URL.Path, "/swagger/") {
				next.ServeHTTP(w, r)
				return
			}

			tokenStr, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || tokenStr == "" {
				unauthorized(w, "Missing or malformed token")
				return
			}

			username, role, err := auth.ParseToken(tokenStr, secret)
			if err != nil {
				unauthorized(w, "Invalid token")
				return
			}

			ctx := context.WithValue(r.Context(), UsernameKey, username)
			ctx = context.WithValue(ctx, RoleKey, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
