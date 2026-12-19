package domains

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type AuthSession struct {
	Id               pgtype.UUID `json:"session_id" db:"id"`
	UserId           pgtype.UUID `json:"user_id" db:"user_id"`
	HashRefreshToken string      `json:"refresh_token" db:"hash_refresh_token"`
	IsRevoked        bool        `json:"is_revoked" db:"is_revoked"`
	CreatedAt        time.Time   `json:"created_at" db:"created_at"`
	ExpiresAt        time.Time   `json:"expires_at" db:"expires_at"`
}
