package auth

import (
	"context"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/fury175/maestro/backend/internal/apperrors"
	"github.com/fury175/maestro/backend/internal/env"
	"github.com/jwx-go/jwkfetch/v4"
	"github.com/lestrrat-go/jwx/v4/jwt"
)

type contextKey string

const userIDKey contextKey = "userID"

func UserID(ctx context.Context) string {
	userID, _ := ctx.Value(userIDKey).(string)
	return userID
}

func AuthMiddleware(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		raw, ok := strings.CutPrefix(ctx.Header("Authorization"), "Bearer ")
		if !ok || raw == "" {
			apperrors.AbortUnauthorized(api, ctx, "missing bearer token")
			return
		}

		jwkURL := env.GetString("AUTH_JWKS_URL", "http://localhost:5001/api/auth/jwks")
		keyset, err := jwkfetch.NewClient().Fetch(ctx.Context(), jwkURL)
		if err != nil {
			apperrors.AbortInternalServerError(api, ctx)
			return
		}

		token, err := jwt.Parse([]byte(raw), jwt.WithKeySet(keyset))
		if err != nil {
			apperrors.AbortUnauthorized(api, ctx, "invalid token")
			return
		}

		userID, ok := token.Subject()
		if !ok || userID == "" {
			apperrors.AbortUnauthorized(api, ctx, "unauthorized")
			return
		}

		next(huma.WithValue(ctx, userIDKey, userID))
	}
}
