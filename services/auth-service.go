package services

import (
	"book_worm_backend/domains"
	"book_worm_backend/stores"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func hashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

type loginReturnType struct {
	AuthSession  *domains.AuthSession
	AccessToken  string
	RefreshToken string
	Error        error
}

type createAccountReturnType struct {
	User         *domains.User
	AuthSession  *domains.AuthSession
	AccessToken  string
	RefreshToken string
	Error        error
}

func Login(repo *stores.AuthRepository, credentials *domains.LoginRequest) loginReturnType {
	user_id, username, err := repo.VerifyLogin(credentials)
	if err != nil {
		fmt.Printf("Invalid credentials %v\n", err)
		return loginReturnType{AuthSession: &domains.AuthSession{}, RefreshToken: "", AccessToken: "", Error: err}
	}

	refreshToken, refreshClaims, err := GenerateToken(user_id, username, TokenRefresh, 1440)
	if err != nil {
		fmt.Printf("Unable to create refresh token: %v\n", err)
		return loginReturnType{AuthSession: &domains.AuthSession{}, RefreshToken: "", AccessToken: "", Error: err}
	}

	hash_refresh_token := hashRefreshToken(refreshToken)

	tx, err := repo.DB.Begin()
	if err != nil {
		fmt.Printf("Unable to start login transaction: %v\n", err)
		return loginReturnType{AuthSession: &domains.AuthSession{}, RefreshToken: "", AccessToken: "", Error: err}
	}
	defer tx.Rollback()

	session, err := repo.CreateAuthSession(tx, &domains.AuthSession{
		UserId:           user_id,
		HashRefreshToken: hash_refresh_token,
		IsRevoked:        false,
		CreatedAt:        refreshClaims.IssuedAt.Time,
		ExpiresAt:        refreshClaims.ExpiresAt.Time,
	})

	if err != nil {
		fmt.Printf("Unable to create new auth session: %v\n", err)
		return loginReturnType{AuthSession: &domains.AuthSession{}, RefreshToken: "", AccessToken: "", Error: err}
	}

	accessToken, _, err := GenerateToken(user_id, username, TokenAccess, 15)
	if err != nil {
		fmt.Printf("Unable to create access token: %v\n", err)
		return loginReturnType{AuthSession: &domains.AuthSession{}, RefreshToken: "", AccessToken: "", Error: err}
	}

	if err := tx.Commit(); err != nil {
		fmt.Printf("Unable to commit login: %v\n", err)
		return loginReturnType{AuthSession: &domains.AuthSession{}, RefreshToken: "", AccessToken: "", Error: err}
	}

	return loginReturnType{AuthSession: session, RefreshToken: refreshToken, AccessToken: accessToken, Error: nil}
}

func CreateAccount(repo *stores.AuthRepository, req *domains.CreateAccountRequest) createAccountReturnType {
	hashPassword, passwordError := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if passwordError != nil {
		return createAccountReturnType{Error: passwordError}
	}

	tx, err := repo.DB.Begin()
	if err != nil {
		fmt.Printf("Unable to start signup transaction: %v\n", err)
		return createAccountReturnType{Error: err}
	}
	defer tx.Rollback()

	user, err := repo.CreateAccount(tx, req, hashPassword)

	if err != nil {
		fmt.Printf("Unable to create new account %v\n", err)
		return createAccountReturnType{Error: err}
	}

	refreshToken, refreshClaims, err := GenerateToken(user.Id, user.Username, TokenRefresh, 1440)
	if err != nil {
		fmt.Printf("Unable to create refresh token: %v\n", err)
		return createAccountReturnType{Error: err}
	}

	hash_refresh_token := hashRefreshToken(refreshToken)

	session, err := repo.CreateAuthSession(tx, &domains.AuthSession{
		UserId:           user.Id,
		HashRefreshToken: hash_refresh_token,
		IsRevoked:        false,
		CreatedAt:        refreshClaims.IssuedAt.Time,
		ExpiresAt:        refreshClaims.ExpiresAt.Time,
	})

	if err != nil {
		fmt.Printf("Unable to create new auth session: %v\n", err)
		return createAccountReturnType{Error: err}
	}

	accessToken, _, err := GenerateToken(user.Id, user.Username, TokenAccess, 15)
	if err != nil {
		fmt.Printf("Unable to create access token: %v\n", err)
		return createAccountReturnType{Error: err}
	}

	if err := tx.Commit(); err != nil {
		fmt.Printf("Unable to commit signup: %v\n", err)
		return createAccountReturnType{Error: err}
	}

	return createAccountReturnType{User: user, AuthSession: session, RefreshToken: refreshToken, AccessToken: accessToken, Error: nil}
}
