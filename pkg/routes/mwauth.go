package routes

import (
	"context"
	"net/http"
	"strings"

	"github.com/diagnosis/todo-hello/pkg/auth"
	"github.com/golang-jwt/jwt/v5"
)

type ctxKey int

const userIDKey ctxKey = 1

func withUserID(r *http.Request, uid int64) *http.Request {
	ctx := r.Context()
	ctx = context.WithValue(ctx, userIDKey, uid)
	return r.WithContext(ctx)
}

func UserIDFromCtx(r *http.Request) (int64, bool) {
	v := r.Context().Value(userIDKey)
	if v == nil {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if h == "" || !strings.HasPrefix(h, "Bearer ") { // <-- include space
			writeErr(w, http.StatusUnauthorized, "missing token")
			return
		}
		raw := strings.TrimPrefix(h, "Bearer ") // <-- keep the space here too
		tok, err := auth.ParseToken(raw)
		if err != nil || !tok.Valid {
			writeErr(w, http.StatusUnauthorized, err.Error())
			return
		}
		claims, ok := tok.Claims.(jwt.MapClaims)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "invalid claims")
			return
		}
		sub, ok := claims["sub"].(float64)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "invalid subject")
			return
		}
		next.ServeHTTP(w, withUserID(r, int64(sub)))
	})
}
