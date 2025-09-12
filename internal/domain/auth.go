package domain

import "time"

type RefreshToken struct {
	ID        int64
	UserID    int64
	TokenHash string
	IssuedAt  time.Time
	ExpiresAt time.Time
	RevokedAt *time.Time
	ParentID  *int64
	UserAgent string
	IPAddress *string
}

func (rt RefreshToken) IsValid() bool {
	return rt.RevokedAt == nil && time.Now().Before(rt.ExpiresAt)
}

type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"-"` // Not exposed in JSON
}

type TokenClaims struct {
	UserID int64  `json:"sub"`
	Email  string `json:"email"`
	Role   Role   `json:"role"`
}