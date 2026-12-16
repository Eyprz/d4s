package handler

import (
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func SlogMiddleware() echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogMethod:   true,
		LogRemoteIP: true,
		LogLatency:  true,

		HandleError: true,

		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			var logFunc func(msg string, args ...any)
			switch {
			case v.Status >= 500:
				logFunc = slog.Error
			case v.Status >= 400:
				logFunc = slog.Warn
			default:
				logFunc = slog.Info
			}

			logFunc("http_request",
				slog.String("method", v.Method),
				slog.String("uri", v.URI),
				slog.Int("status", v.Status),
				slog.String("latency", v.Latency.String()),
				slog.String("remote_ip", v.RemoteIP),
			)
			return nil
		},
	})
}
