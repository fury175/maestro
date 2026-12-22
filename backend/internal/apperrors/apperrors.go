package apperrors

import (
	"context"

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
	method, path := "-", "-"
	if humaCtx := GetHumaCtx(ctx); humaCtx != nil {
		method, path = humaCtx.Method(), humaCtx.URL().Path
	}
	return []any{"method", method, "path", path, "error", err.Error()}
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
