// routes/auth_refresh.go
package routes

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/diagnosis/todo-hello/pkg/auth"
	"github.com/diagnosis/todo-hello/pkg/httpx"
	"github.com/diagnosis/todo-hello/pkg/repo/user"
)

func HandleRefresh(users user.UserRepo, refresh user.RefreshRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1) read cookie
		rtCookie, err := r.Cookie("rt")
		if err != nil || rtCookie.Value == "" {
			writeErr(w, http.StatusUnauthorized, "missing refresh")
			return
		}
		hash := auth.HashRefreshToken(rtCookie.Value)

		// 2) lookup
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		rt, err := refresh.GetByHash(ctx, hash)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusUnauthorized, "invalid refresh")
			} else {
				writeErr(w, http.StatusInternalServerError, "refresh lookup failed")
			}
			return
		}
		if rt.RevokedAt != nil || time.Now().After(rt.ExpiresAt) {
			writeErr(w, http.StatusUnauthorized, "expired/ revoked refresh")
			return
		}

		// 3) rotate: revoke old, insert new
		_ = refresh.Revoke(ctx, rt.ID)

		newRaw, err := auth.NewRefreshTokenRaw()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "refresh mint failed")
			return
		}
		newHash := auth.HashRefreshToken(newRaw)
		_, err = refresh.Create(ctx, user.RefreshToken{
			UserID:    rt.UserID,
			TokenHash: newHash,
			IssuedAt:  time.Now(),
			ExpiresAt: time.Now().Add(auth.RefreshTTL),
			ParentID:  &rt.ID,
			UserAgent: r.UserAgent(),
		})
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "refresh store failed")
			return
		}

		// 4) set new cookie
		httpx.SetRefreshCookie(w, "rt", newRaw, auth.RefreshTTL /*secure=*/, false)

		// 5) issue access token
		u, err := users.GetUserByID(rt.UserID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "user load failed")
			return
		}
		access, err := auth.GenerateToken(u.ID, u.Email)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "token failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"access_token": access})
	}
}
