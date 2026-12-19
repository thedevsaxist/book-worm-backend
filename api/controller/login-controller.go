package controller

import (
	"book_worm_backend/domains"
	"book_worm_backend/services"
	"book_worm_backend/stores"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func LoginController(w http.ResponseWriter, r *http.Request, repo *stores.AuthRepository, profileRepo *stores.ProfileRepository) {

	defer r.Body.Close()

	var loginReq domains.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		fmt.Printf("Invalid credentials %v", err)
		http.Error(w, "Invalid login credentials", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(loginReq); err != nil {
		fmt.Printf("Invalid credentials %v", err)
		http.Error(w, "Invalid login credentials", http.StatusBadRequest)
		return
	}

	result := services.Login(repo, &loginReq)
	if errors.Is(result.Error, stores.ErrInvalidCredentials) {
		fmt.Printf("Invalid credentials %v", result.Error)
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return

	}

	if result.Error != nil {
		fmt.Printf("Invalid credentials %v", result.Error)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	user, err := profileRepo.GetUserByEmail(loginReq.Email)

	if errors.Is(err, stores.ErrInvalidCredentials) {
		fmt.Printf("Invalid credentials %v", err)
		http.Error(w, "Invalid Credentials", http.StatusBadRequest)
		return
	}

	if err != nil {
		fmt.Printf("Internal Server Error %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(domains.LoginResponse{
		SessionId:    result.AuthSession.Id,
		User:         user,
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresAt:    result.AuthSession.ExpiresAt,
	})

	fmt.Printf("%v Logged in successfully \n", user.Username)

}
