package apperrors

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/fury175/maestro/backend/internal/logger"

	"go.uber.org/zap"
)

type humaCtxKey struct{}

func GetHumaCtx(ctx context.Context) huma.Context {
	val, _ := ctx.Value(humaCtxKey{}).(huma.Context)
	return val
}

func Middleware(ctx huma.Context, next func(huma.Context)) {
	next(huma.WithValue(ctx, humaCtxKey{}, ctx))
}

func log() *zap.SugaredLogger {
	return logger.Log.WithOptions(zap.AddCallerSkip(1))
}

func logFields(ctx context.Context, err error) []any {
	// Outside a huma request (workers, cron, background jobs) there is no huma ctx
	if humaCtx := GetHumaCtx(ctx); humaCtx != nil {
		return humaCtxFields(humaCtx, err)
	}
	return []any{"method", "-", "path", "-", "error", err.Error()}
}

func humaCtxFields(ctx huma.Context, err error) []any {
	return []any{"method", ctx.Method(), "path", ctx.URL().Path, "error", err.Error()}
}

func InternalServerError(ctx context.Context, error error) error {
	log().Errorw("internal server error", logFields(ctx, error)...)
	return huma.Error500InternalServerError("something went wrong, try again")
}

func NotFoundError(ctx context.Context, err error) error {
	log().Warnw("not found", logFields(ctx, err)...)
	return huma.Error404NotFound(err.Error())
}

func ConflictError(ctx context.Context, err error) error {
	log().Warnw("conflict", logFields(ctx, err)...)
	return huma.Error409Conflict(err.Error())
}

func UnprocessableEntityError(ctx context.Context, err error) error {
	log().Warnw("unprocessable entity", logFields(ctx, err)...)
	return huma.Error422UnprocessableEntity(err.Error())
}

func UnauthorizedAccessError(ctx context.Context, err error) error {
	log().Warnw("unauthorized access", logFields(ctx, err)...)
	return huma.Error401Unauthorized(err.Error())
}

// Middleware can't return errors to huma the way handlers do, so these write
func AbortUnauthorized(api huma.API, ctx huma.Context, msg string) {
	huma.WriteErr(api, ctx, http.StatusUnauthorized, msg)
}

// AbortInternalServerError writes a generic 500.
func AbortInternalServerError(api huma.API, ctx huma.Context) {
	huma.WriteErr(api, ctx, http.StatusInternalServerError, "something went wrong, try again")
}
