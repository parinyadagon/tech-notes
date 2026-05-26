package logging

import (
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	gommonlog "github.com/labstack/gommon/log"
	"go.uber.org/zap"
)

// NewLogger creates a configured *zap.Logger.
//
//   - "production"  → JSON output, WARN level and above
//   - anything else → console output, DEBUG level and above
func NewLogger(env string) (*zap.Logger, error) {
	if env == "production" {
		return zap.NewProduction()
	}
	return zap.NewDevelopment()
}

// ConfigureEcho sets the Echo logger level and attaches request logging
// middleware appropriate for the given environment.
//
//   - "production"  → WARN level; logs only 4xx and 5xx requests
//   - anything else → DEBUG level; logs every request
func ConfigureEcho(e *echo.Echo, env string) {
	if env == "production" {
		e.Logger.SetLevel(gommonlog.WARN)
		e.Use(echomw.RequestLoggerWithConfig(productionLoggerConfig()))
	} else {
		e.Logger.SetLevel(gommonlog.DEBUG)
		e.Use(echomw.RequestLoggerWithConfig(developmentLoggerConfig()))
	}
}

func developmentLoggerConfig() echomw.RequestLoggerConfig {
	return echomw.RequestLoggerConfig{
		LogMethod:   true,
		LogURI:      true,
		LogStatus:   true,
		LogLatency:  true,
		LogRemoteIP: true,
		LogError:    true,
		HandleError: true,
		LogValuesFunc: func(c echo.Context, v echomw.RequestLoggerValues) error {
			if v.Error != nil {
				c.Logger().Errorf("REQUEST method=%s uri=%s status=%d latency=%s ip=%s error=%v",
					v.Method, v.URI, v.Status, v.Latency, v.RemoteIP, v.Error)
			} else {
				c.Logger().Infof("REQUEST method=%s uri=%s status=%d latency=%s ip=%s",
					v.Method, v.URI, v.Status, v.Latency, v.RemoteIP)
			}
			return nil
		},
	}
}

func productionLoggerConfig() echomw.RequestLoggerConfig {
	return echomw.RequestLoggerConfig{
		LogMethod:   true,
		LogURI:      true,
		LogStatus:   true,
		LogLatency:  true,
		LogRemoteIP: true,
		LogError:    true,
		HandleError: true,
		LogValuesFunc: func(c echo.Context, v echomw.RequestLoggerValues) error {
			if v.Error != nil || v.Status >= 500 {
				c.Logger().Errorf("REQUEST method=%s uri=%s status=%d latency=%s ip=%s error=%v",
					v.Method, v.URI, v.Status, v.Latency, v.RemoteIP, v.Error)
			} else if v.Status >= 400 {
				c.Logger().Warnf("REQUEST method=%s uri=%s status=%d latency=%s ip=%s",
					v.Method, v.URI, v.Status, v.Latency, v.RemoteIP)
			}
			return nil
		},
	}
}
