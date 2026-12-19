package stores

import (
	"book_worm_backend/domains"
	"database/sql"
	"errors"
)

type ProfileRepository struct {
	DB *sql.DB
}

func GetUserById() {}

func (p *ProfileRepository) GetUserByEmail(email string) (domains.User, error) {
	var user domains.User
	err := p.DB.QueryRow(`
		SELECT id, 
			email, 
			first_name, 
			last_name, 
			is_premium, 
			username, 
			COALESCE(profile_picture_url, ''), 
			created_at, 
			COALESCE(updated_at, created_at)
		FROM users WHERE email = $1 AND deleted_at IS NULL`,
		email,
	).Scan(
		&user.Id, &user.Email, &user.FirstName,
		&user.LastName, &user.IsPremium, &user.Username,
		&user.ProfilePictureURL, &user.CreatedAt, &user.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domains.User{}, ErrInvalidCredentials
	}

	if err != nil {
		return domains.User{}, err
	}

	return user, nil
}
