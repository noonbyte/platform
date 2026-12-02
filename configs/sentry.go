package configs

type SentryConfiguration struct {
	DSN         string
	Environment string
	Release     string
}

func GetSentryConfiguration() *SentryConfiguration {
	return &SentryConfiguration{
		DSN:         GetEnv("SENTRY_DSN", ""),
		Environment: GetEnv("SENTRY_ENVIRONMENT", "production"),
		Release:     GetEnv("SENTRY_RELEASE", ""),
	}
}
