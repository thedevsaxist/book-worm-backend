package middleware

import "net/http"

type middleware func(http.Handler) http.Handler

func LoadMiddlewares(h http.Handler) http.Handler {
	for _, m := range middlewares {
		h = m(h)
	}

	return h
}

var middlewares = []middleware{
	AuthMiddleware,
	RecoveryMiddleware,
}
