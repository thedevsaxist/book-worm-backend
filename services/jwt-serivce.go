package services

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func jwtSecret() ([]byte, error) {
	jwtSecretString := os.Getenv("JWT_SECRET")

	if jwtSecretString == "" {
		err := errors.New("Missing JWT secret key")
		return nil, err
	}

	return []byte(jwtSecretString), nil
}

type JWTCustomClaims struct {
	Id       pgtype.UUID `json:"id" db:"id"`
	Username string      `json:"username" db:"username"`
	jwt.RegisteredClaims
}

func GenerateToken(id pgtype.UUID, username string, expires_at_in_minutes int) (string, *JWTCustomClaims, error) {
	claims := JWTCustomClaims{
		Id:       id,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expires_at_in_minutes) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	secret, err := jwtSecret()
	if err != nil {
		return "", nil, err
	}

	signed, err := token.SignedString(secret)

	return signed, &claims, err
}

func VerifyToken(tokenString string) (*JWTCustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTCustomClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", t.Header["alg"])
		}

		return jwtSecret()
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWTCustomClaims)

	if !ok || !token.Valid {
		return nil, errors.New("Invalid token")
	}

	return claims, nil
}
