package sentry

import (
	"time"

	"github.com/getsentry/sentry-go"

	"github.com/noonbyte/platform/configs"
)

func Init(cfg *configs.SentryConfiguration) error {
	if cfg == nil || cfg.DSN == "" {
		return nil
	}

	return sentry.Init(sentry.ClientOptions{
		Dsn:         cfg.DSN,
		Environment: cfg.Environment,
		Release:     cfg.Release,

		AttachStacktrace: true,

		EnableTracing: false,

		SendDefaultPII: false,
	})
}

func Flush() bool {
	return sentry.Flush(2 * time.Second)
}
