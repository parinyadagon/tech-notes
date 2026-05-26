package middleware

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"personal-bloggx/internal/logging"
)

const traceIDHeader = "X-Trace-ID"

// errorDetailKey is the Echo context key used by httphelper.HandleError to
// store the original (un-sanitised) error so the middleware can log it.
const ErrorDetailKey = "error_detail"

// RequestLogger returns an Echo middleware that:
//  1. Extracts or generates a Trace ID (UUID v4) from the X-Trace-ID header.
//  2. Echoes the Trace ID back in the response header.
//  3. Attaches a request-scoped *zap.Logger (with trace_id field) to the
//     request context so business-logic layers can call logging.FromContext.
//  4. After the handler returns, emits a single structured access-log entry.
//     Log level depends on HTTP status:
//     - ERROR  for 5xx  (unexpected server faults)
//     - WARN   for 4xx  (client errors / expected domain errors)
//     - INFO   for 2xx/3xx (skipped in production to reduce noise)
//  5. If httphelper.HandleError stored the original error under the
//     ErrorDetailKey context key, that error is included in the log entry.
func RequestLogger(log *zap.Logger, env string) echo.MiddlewareFunc {
	production := env == "production"

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// ── 1. Trace ID ─────────────────────────────────────────────────
			traceID := c.Request().Header.Get(traceIDHeader)
			if traceID == "" {
				traceID = uuid.NewString()
			}
			c.Response().Header().Set(traceIDHeader, traceID)

			// ── 2. Request-scoped logger → context ───────────────────────────
			reqLog := log.With(zap.String("trace_id", traceID))
			ctx := logging.WithLogger(c.Request().Context(), reqLog)
			c.SetRequest(c.Request().WithContext(ctx))

			// ── 3. Run handler ───────────────────────────────────────────────
			start := time.Now()
			err := next(c)
			latencyMs := time.Since(start).Milliseconds()

			// ── 4. Resolve final HTTP status code ────────────────────────────
			status := c.Response().Status
			if err != nil {
				var he *echo.HTTPError
				if echoErr, ok := err.(*echo.HTTPError); ok {
					he = echoErr
					status = he.Code
				} else {
					status = http.StatusInternalServerError
				}
			}

			// ── 5. Build structured fields ───────────────────────────────────
			fields := []zap.Field{
				zap.String("trace_id", traceID),
				zap.String("method", c.Request().Method),
				zap.String("path", c.Request().URL.Path),
				zap.Int("status", status),
				zap.Int64("latency_ms", latencyMs),
				zap.String("remote_ip", c.RealIP()),
				zap.String("user_agent", c.Request().UserAgent()),
			}

			// ── 6. Attach error detail ───────────────────────────────────────
			// httphelper.HandleError stores the original unsanitised error here
			// before converting it to a sanitised echo.HTTPError for the client.
			if origErr, ok := c.Get(ErrorDetailKey).(error); ok && origErr != nil {
				fields = append(fields, zap.NamedError("error_detail", origErr))
			} else if err != nil {
				// Fallback for errors returned without going through HandleError
				// (e.g. echo.NewHTTPError called directly, BindAndValidate failures).
				// These are already user-facing messages — safe to log as-is.
				fields = append(fields, zap.String("error_detail", err.Error()))
			}

			// ── 7. Emit access log at the appropriate level ──────────────────
			switch {
			case status >= http.StatusInternalServerError:
				reqLog.Error("request", fields...)
			case status >= http.StatusBadRequest:
				reqLog.Warn("request", fields...)
			default:
				// In production, skip successful request logs to reduce noise.
				if !production {
					reqLog.Info("request", fields...)
				}
			}

			return err
		}
	}
}
