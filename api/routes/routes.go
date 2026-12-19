package routes

import (
	"book_worm_backend/stores"

	"github.com/gorilla/mux"
)

func RegisterRoutes(repos *Repositories) *mux.Router {
	router := mux.NewRouter().StrictSlash(true)

	auth := router.PathPrefix("/auth").Subrouter()
	RegisterAuthRoutes(auth, &AuthHandler{Auth: repos.Auth, Profile: repos.Profile})

	// profile := router.PathPrefix("/profile").Subrouter()

	return router
}

type Repositories struct {
	Auth    *stores.AuthRepository
	Profile *stores.ProfileRepository
}
