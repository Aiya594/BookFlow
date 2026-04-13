package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type ctxKey string

const (
	CtxUserID     ctxKey = "user_id"
	CtxProviderID ctxKey = "provider_id"
	CtxRole       ctxKey = "role"
)

func UserIDFromContext(ctx context.Context) (int64, bool) {
	v := ctx.Value(CtxUserID)
	id, ok := v.(int64)
	return id, ok
}

func ProviderIDFromContext(ctx context.Context) (int64, bool) {
	v := ctx.Value(CtxProviderID)
	id, ok := v.(int64)
	return id, ok
}

func RoleFromContext(ctx context.Context) (string, bool) {
	v := ctx.Value(CtxRole)
	role, ok := v.(string)
	return role, ok
}

type Claims struct {
	UserID     int64  `json:"user_id"`
	Role       string `json:"role"`
	ProviderID int64  `json:"provider_id"`
	jwt.RegisteredClaims
}

func AuthJWT(secret string, logger *slog.Logger) func(http.Handler) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth == "" {
				http.Error(w, "missing Authorization header", http.StatusUnauthorized)
				return
			}

			const prefix = "Bearer "
			if !strings.HasPrefix(auth, prefix) {
				http.Error(w, "invalid Authorization header format", http.StatusUnauthorized)
				return
			}

			tokenStr := strings.TrimSpace(strings.TrimPrefix(auth, prefix))
			if tokenStr == "" {
				http.Error(w, "empty bearer token", http.StatusUnauthorized)
				return
			}

			claims := &Claims{}
			_, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (any, error) {
				// enforce HMAC
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("unexpected signing method")
				}
				return []byte(secret), nil
			}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}))

			if err != nil {
				logger.Warn("jwt parse failed", "err", err)
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}

			// Basic claim validation
			if claims.UserID <= 0 || claims.Role == "" {
				http.Error(w, "invalid token claims", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), CtxUserID, claims.UserID)
			ctx = context.WithValue(ctx, CtxRole, claims.Role)

			if claims.Role == "provider" {
				ctx = context.WithValue(ctx, CtxProviderID, claims.UserID)
			}

			next.ServeHTTP(w, r.WithContext(ctx))

		})
	}
}

func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rRole, ok := RoleFromContext(r.Context())
			if !ok || rRole == "" {
				http.Error(w, "missing role in context", http.StatusUnauthorized)
				return
			}

			if rRole != role && !(rRole == "admin" && role != "admin") {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func Chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func RequireJSON() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ct := r.Header.Get("Content-Type")
			if !strings.Contains(strings.ToLower(ct), "application/json") {
				http.Error(w, "content-type must be application/json", http.StatusUnsupportedMediaType)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
