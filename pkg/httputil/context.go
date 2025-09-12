package httputil

import (
	"context"
	"todo-api/internal/domain"
)

type contextKey string

const (
	userIDKey    contextKey = "user_id"
	userClaimsKey contextKey = "user_claims"
)

func SetUserContext(ctx context.Context, claims *domain.TokenClaims) context.Context {
	ctx = context.WithValue(ctx, userIDKey, claims.UserID)
	ctx = context.WithValue(ctx, userClaimsKey, claims)
	return ctx
}

func GetUserIDFromContext(ctx context.Context) int64 {
	if userID, ok := ctx.Value(userIDKey).(int64); ok {
		return userID
	}
	return 0
}

func GetUserClaimsFromContext(ctx context.Context) *domain.TokenClaims {
	if claims, ok := ctx.Value(userClaimsKey).(*domain.TokenClaims); ok {
		return claims
	}
	return nil
}