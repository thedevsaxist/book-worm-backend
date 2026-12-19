package controller

import (
	"book_worm_backend/domains"
	"book_worm_backend/services"
	"book_worm_backend/stores"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

func CreateAccountController(w http.ResponseWriter, r *http.Request, repo *stores.AuthRepository) {
	defer r.Body.Close()

	var createAccountRequest *domains.CreateAccountRequest

	if err := json.NewDecoder(r.Body).Decode(&createAccountRequest); err != nil {
		fmt.Printf("Invalid Signup request: %v\n", err)
		http.Error(w, "Invalid Signup request", http.StatusBadRequest)
		return
	}

	if createAccountRequest == nil {
		fmt.Println("Invaid create account request: Body was empty")
		http.Error(w, "Invaid create account request", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(createAccountRequest); err != nil {
		fmt.Printf("Invalid create account request: %v\n", err)
		http.Error(w, "Invaid create account request", http.StatusBadRequest)
		return
	}

	result := services.CreateAccount(repo, createAccountRequest)

	if errors.Is(result.Error, stores.ErrEmailTaken) {
		fmt.Printf("An account with that email already exists %v\n", result.Error)
		http.Error(w, "An account with that email already exists", http.StatusConflict)
		return

	}

	if errors.Is(result.Error, stores.ErrUsernameTaken) {
		fmt.Printf("An account with that username already exists %v\n", result.Error)
		http.Error(w, "An account with that username already exists", http.StatusConflict)
		return

	}

	if result.Error != nil {
		fmt.Printf("Something went wrong: %v\n", result.Error)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(domains.LoginResponse{
		SessionId:    result.AuthSession.Id,
		User:         *result.User,
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresAt:    result.AuthSession.ExpiresAt,
	})

	fmt.Printf("Account created successfully for user with email %v and username %v\n", result.User.Email, result.User.Username)
}
