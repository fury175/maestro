package env

import (
	"os"
	"strings"

	"github.com/fury175/maestro/backend/internal/logger"
	"go.uber.org/zap"
)

func GetString(key string, fallback ...string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	if len(fallback) > 0 && strings.TrimSpace(fallback[0]) != "" {
		return fallback[0]
	}
	logger.Log.WithOptions(zap.AddCallerSkip(1)).Fatalf("env: required variable %s is missing and no fallback provided", key)
	return ""
}
