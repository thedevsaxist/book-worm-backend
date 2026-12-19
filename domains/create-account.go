package domains

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type CreateAccountRequest struct {
	Email     string `json:"email" validate:"required,email,max=254"`
	Password  string `json:"password" validate:"required,min=8,max=72"`
	Username  string `json:"username" validate:"required,min=4,max=20,alphanum"`
	FirstName string `json:"first_name" validate:"required,max=100"`
	LastName  string `json:"last_name" validate:"required,max=100"`
}

type CreateAccountResponse struct {
	SessionId    pgtype.UUID `json:"session_id"`
	User         User        `json:"user"`
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresAt    time.Time   `json:"expires_at"`
}
