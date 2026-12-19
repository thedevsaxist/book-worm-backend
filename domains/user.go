package domains

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type User struct {
	Id                pgtype.UUID `json:"id" db:"id"`
	FirstName         string      `json:"first_name" db:"first_name"`
	LastName          string      `json:"last_name" db:"last_name"`
	Username          string      `json:"username" db:"username"`
	Email             string      `json:"email" db:"email"`
	IsPremium         bool        `json:"is_premium" db:"is_premium"`
	ProfilePictureURL string      `json:"profile_picture_url" db:"profile_picture_url"`
	CreatedAt         time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at" db:"updated_at"`
}
