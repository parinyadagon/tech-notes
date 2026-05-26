package logging

import (
	"context"
	"sync/atomic"
	"unsafe"

	"go.uber.org/zap"
)

// global is the fallback logger used by FromContext when no logger is stored
// in the context (e.g. background goroutines started before the first request).
// Initialised to a no-op logger; replaced by SetGlobal in main.go.
var global unsafe.Pointer // stores *zap.Logger

func init() {
	nop := zap.NewNop()
	atomic.StorePointer(&global, unsafe.Pointer(nop))
}

// SetGlobal replaces the package-level fallback logger.
// Call this once in main after NewLogger returns.
func SetGlobal(l *zap.Logger) {
	atomic.StorePointer(&global, unsafe.Pointer(l))
}

func getGlobal() *zap.Logger {
	return (*zap.Logger)(atomic.LoadPointer(&global))
}

// NewLogger creates a configured *zap.Logger with caller information enabled.
//
//   - "production"  → JSON output, WARN level and above
//   - anything else → console output, DEBUG level and above
func NewLogger(env string) (*zap.Logger, error) {
	if env == "production" {
		cfg := zap.NewProductionConfig()
		return cfg.Build(zap.AddCaller())
	}
	cfg := zap.NewDevelopmentConfig()
	return cfg.Build(zap.AddCaller())
}

// contextKey is an unexported type used as the context value key for a Logger.
type contextKey struct{}

// WithLogger returns a new context carrying the given logger.
func WithLogger(ctx context.Context, l *zap.Logger) context.Context {
	return context.WithValue(ctx, contextKey{}, l)
}

// FromContext returns the logger stored in ctx.
// Falls back to the package-level global logger if none is found,
// so callers in background goroutines always get a working logger.
func FromContext(ctx context.Context) *zap.Logger {
	if l, ok := ctx.Value(contextKey{}).(*zap.Logger); ok && l != nil {
		return l
	}
	return getGlobal()
}
