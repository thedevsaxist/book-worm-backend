package middleware

import (
	"book_worm_backend/services"
	"context"
	"net/http"
	"strings"
)

var exemptions = []string{
	"/auth/login", "/auth/create-account",
}

type ctxKey struct{}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authenticationHeader := r.Header.Get("Authorization")

		path := r.URL.Path

		for _, e := range exemptions {
			if path == e {
				next.ServeHTTP(w, r)
				return
			}

		}

		if !strings.HasPrefix(authenticationHeader, "Bearer ") {
			http.Error(w, "Invalid auth token", http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimPrefix(authenticationHeader, "Bearer ")

		if tokenString == "" {
			http.Error(w, "Invalid auth token", http.StatusUnauthorized)
			return
		}

		claims, err := services.VerifyToken(tokenString)

		if err != nil || claims.TokenType != services.TokenAccess {
			http.Error(w, "Invalid auth token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), ctxKey{}, claims)

		next.ServeHTTP(w, r.WithContext(ctx))
	})

}
