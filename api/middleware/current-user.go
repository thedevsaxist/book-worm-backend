package middleware

import (
	"book_worm_backend/services"
	"context"
)

func CurrentUser(ctx context.Context) (*services.JWTCustomClaims, bool){
	claims, ok := ctx.Value(ctxKey{}).(*services.JWTCustomClaims)
	return claims, ok
}