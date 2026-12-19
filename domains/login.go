package domains

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type LoginResponse struct {
	SessionId    pgtype.UUID `json:"session_id"`
	User         User        `json:"user"`
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresAt    time.Time   `json:"expires_at"`
}
