package routes

import (
	"book_worm_backend/api/controller"
	"book_worm_backend/stores"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type AuthHandler struct {
	Auth    *stores.AuthRepository
	Profile *stores.ProfileRepository
}

func RegisterAuthRoutes(r *mux.Router, h *AuthHandler) {
	r.HandleFunc("/login", h.LoginRoute).Methods(http.MethodPost)
	r.HandleFunc("/create-account", h.CreateAccountRoute).Methods(http.MethodPost)
	r.HandleFunc("/refresh-token", h.RefreshTokenRoute).Methods(http.MethodPost)
	r.HandleFunc("/log-out", h.LogOutRoute).Methods(http.MethodPost)
	r.HandleFunc("/forgot-password", h.ForgotPasswordRoute).Methods(http.MethodPost)
}

func (h *AuthHandler) LoginRoute(w http.ResponseWriter, r *http.Request) {
	controller.LoginController(w, r, h.Auth, h.Profile)
}

func (h *AuthHandler) CreateAccountRoute(w http.ResponseWriter, r *http.Request) {
	controller.CreateAccountController(w, r, h.Auth)
}

func (h *AuthHandler) RefreshTokenRoute(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "Sorry! We couldn't find what you were looking for"})
}

func (h *AuthHandler) LogOutRoute(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "Sorry! We couldn't find what you were looking for"})
}

func (h *AuthHandler) ForgotPasswordRoute(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "Sorry! We couldn't find what you were looking for"})
}
