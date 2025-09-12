package user

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshToken struct {
	ID        int64
	UserID    int64
	TokenHash string
	IssuedAt  time.Time
	ExpiresAt time.Time
	RevokedAt *time.Time
	ParentID  *int64
	UserAgent string
	IPAddr    *string
}

type RefreshRepo interface {
	Create(ctx context.Context, rt RefreshToken) (RefreshToken, error)
	GetByHash(ctx context.Context, hash string) (RefreshToken, error)
	Revoke(ctx context.Context, id int64) error
}

type PGRefreshRepo struct{ pool *pgxpool.Pool }

func NewPGRefreshRepo(p *pgxpool.Pool) *PGRefreshRepo { return &PGRefreshRepo{pool: p} }

func (r *PGRefreshRepo) Create(ctx context.Context, rt RefreshToken) (RefreshToken, error) {
	q := `INSERT INTO refresh_tokens (user_id, token_hash, issued_at, expires_at, parent_id, user_agent, ip_address)
        VALUES ($1,$2,$3,$4,$5,$6,$7)
        RETURNING id, issued_at`
	var id int64
	var issuedAt time.Time
	err := r.pool.QueryRow(ctx, q, rt.UserID, rt.TokenHash, rt.IssuedAt, rt.ExpiresAt, rt.ParentID, rt.UserAgent, rt.IPAddr).
		Scan(&id, &issuedAt)
	if err != nil {
		return RefreshToken{}, err
	}
	rt.ID, rt.IssuedAt = id, issuedAt
	return rt, nil
}

func (r *PGRefreshRepo) GetByHash(ctx context.Context, hash string) (RefreshToken, error) {
	q := `SELECT id, user_id, token_hash, issued_at, expires_at, revoked_at, parent_id, user_agent, ip_address
        FROM refresh_tokens WHERE token_hash = $1`
	var rt RefreshToken
	err := r.pool.QueryRow(ctx, q, hash).Scan(
		&rt.ID, &rt.UserID, &rt.TokenHash, &rt.IssuedAt, &rt.ExpiresAt, &rt.RevokedAt, &rt.ParentID, &rt.UserAgent, &rt.IPAddr,
	)
	return rt, err
}

func (r *PGRefreshRepo) Revoke(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`, id)
	return err
}
