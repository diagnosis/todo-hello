package routes

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/diagnosis/todo-hello/pkg/auth"
	"github.com/diagnosis/todo-hello/pkg/httpx"
	"github.com/diagnosis/todo-hello/pkg/repo/user"
	_ "github.com/jackc/pgconn"
)

func HandleRegister(store user.UserRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json")
			return
		}
		in.Email = strings.TrimSpace(strings.ToLower(in.Email))
		if in.Email == "" || len(in.Password) < 6 {
			writeErr(w, http.StatusBadRequest, "email and password (>=6) required")
			return
		}
		hash, err := auth.HashPassword(in.Password)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "hash failed")
			return
		}
		u, err := store.CreateUser(in.Email, hash)
		if err != nil {
			var msg string
			if Env == "dev" {
				msg = err.Error()
			} else {
				msg = "invalid credentials"
			}
			writeErr(w, http.StatusConflict, msg)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"email": u.Email, "id": u.ID})
	}

}

func HandleLogin(users user.UserRepo, refresh user.RefreshRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json")
			return
		}
		in.Email = strings.TrimSpace(strings.ToLower(in.Email))

		u, err := users.GetUserByEmail(in.Email)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusUnauthorized, "invalid credentials")
			} else {
				writeErr(w, http.StatusInternalServerError, "login failed")
			}
			return
		}
		if !auth.CheckPassword(u.PasswordHash, in.Password) {
			writeErr(w, http.StatusUnauthorized, "invalid credentials")
			return
		}

		// 1) access token (short-lived)
		access, err := auth.GenerateToken(u.ID, u.Email)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "token failed")
			return
		}

		// 2) refresh token (long-lived, opaque + hashed in DB)
		raw, err := auth.NewRefreshTokenRaw()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "refresh failed")
			return
		}
		hash := auth.HashRefreshToken(raw)

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		// store hashed token
		_, err = refresh.Create(ctx, user.RefreshToken{
			UserID:    u.ID,
			TokenHash: hash,
			IssuedAt:  time.Now(),
			ExpiresAt: time.Now().Add(auth.RefreshTTL),
			UserAgent: r.UserAgent(),
		})
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "refresh store failed")
			return
		}

		// 3) set HttpOnly cookie with raw refresh token
		// NOTE: secure=false for local dev; set true in prod
		httpx.SetRefreshCookie(w, "rt", raw, auth.RefreshTTL /*secure*/, false)

		// 4) return access token
		writeJSON(w, http.StatusOK, map[string]any{"access_token": access})
	}
}
func HandleLogout(refresh user.RefreshRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("rt"); err == nil && c.Value != "" {
			hash := auth.HashRefreshToken(c.Value)
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			if rt, err := refresh.GetByHash(ctx, hash); err == nil {
				_ = refresh.Revoke(ctx, rt.ID)
			}
		}
		httpx.ClearRefreshCookie(w, "rt" /*secure=*/, false)
		w.WriteHeader(http.StatusNoContent)
	}
}
