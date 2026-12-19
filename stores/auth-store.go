package stores

import (
	"book_worm_backend/domains"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

type AuthRepository struct {
	DB *sql.DB
}

var (
	ErrInvalidCredentials = errors.New("Invalid Credentials")
	ErrEmailTaken         = errors.New("email already exists")
	ErrUsernameTaken      = errors.New("username already taken")
)

func (a *AuthRepository) CreateAccount(tx *sql.Tx, credentials *domains.CreateAccountRequest, hashPassword []byte) (*domains.User, error) {
	var user domains.User
	var pgErr *pgconn.PgError

	err := tx.QueryRow(`
		INSERT INTO users (
			first_name, 
			last_name, 
			username, 
			email, 
			hash_password
		) 
		VALUES ($1, $2, $3, $4, $5)
		RETURNING 
			id, 
			first_name, 
			last_name, 
			username, 
			email, 
			is_premium, 
			COALESCE(profile_picture_url, ''), 
			created_at, 
			COALESCE(updated_at, created_at)`,
		credentials.FirstName,
		credentials.LastName,
		credentials.Username,
		credentials.Email,
		hashPassword,
	).Scan(
		&user.Id, &user.FirstName, &user.LastName,
		&user.Username, &user.Email, &user.IsPremium,
		&user.ProfilePictureURL, &user.CreatedAt, &user.UpdatedAt,
	)

	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_email_key":
			return nil, ErrEmailTaken
		case "users_username_key":
			return nil, ErrUsernameTaken
		default:
			return nil, fmt.Errorf("Create accoun: %w", err)
		}
	}

	if err != nil {
		return nil, fmt.Errorf("Create accoun: %w", err)
	}

	return &user, nil
}

func (a *AuthRepository) VerifyLogin(credentials *domains.LoginRequest) (pgtype.UUID, string, error) {
	var passwordHash string
	var id pgtype.UUID
	var username string

	err := a.DB.QueryRow(`SELECT hash_password, id, username FROM users WHERE email = $1 AND deleted_at IS NULL`,
		credentials.Email,
	).Scan(&passwordHash, &id, &username)

	if errors.Is(err, sql.ErrNoRows) {
		return pgtype.UUID{}, "", ErrInvalidCredentials
	}

	if err != nil {
		return pgtype.UUID{}, "", fmt.Errorf("look up user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(credentials.Password)); err != nil {
		return pgtype.UUID{}, "", ErrInvalidCredentials
	}

	return id, username, err

}

func (a *AuthRepository) CreateAuthSession(tx *sql.Tx, session *domains.AuthSession) (*domains.AuthSession, error) {
	err := tx.QueryRow(`
	INSERT INTO auth_sessions 
		(user_id, hash_refresh_token, is_revoked, created_at, expires_at) 
		VALUES ($1, $2, $3, $4, $5) 
		RETURNING id`,
		session.UserId,
		session.HashRefreshToken,
		session.IsRevoked,
		session.CreatedAt,
		session.ExpiresAt,
	).Scan(&session.Id)

	if err != nil {
		return nil, fmt.Errorf("Unsable to create new user session: %s", err)
	}

	return session, nil
}
