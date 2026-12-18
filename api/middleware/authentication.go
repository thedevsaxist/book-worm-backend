package middleware

import (
	"book_worm_backend/services"
	"net/http"
	"strings"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authenticationHeader := r.Header.Get("Authorization")

		path := r.URL.Path

		if strings.Contains(path, "/auth/") {
			next.ServeHTTP(w, r)
			return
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

		_, err := services.VerifyToken(tokenString)

		if err != nil {
			http.Error(w, "Invalid auth token", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})

}
