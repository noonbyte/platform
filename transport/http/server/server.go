package server

import (
	"context"
	"fmt"
	"strings"
	"time"

	fibersentry "github.com/gofiber/contrib/v3/sentry"
	logger "github.com/gofiber/contrib/v3/zerolog"

	"github.com/gofiber/contrib/v3/prometheus"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"github.com/noonbyte/platform/configs"
	"github.com/rs/zerolog"
)

func NewApp(c configs.AppConfiguration) *fiber.App {
	app := fiber.New(fiber.Config{
		BodyLimit:    150 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,

		TrustProxy:  true,
		ProxyHeader: "X-Real-IP",
		TrustProxyConfig: fiber.TrustProxyConfig{
			Proxies: c.Proxy.Proxies,
		},
	})

	app.Use(recover.New())
	app.Use(fibersentry.New(fibersentry.Config{
		Repanic:         true,
		WaitForDelivery: false,
	}))

	app.Use(logger.New(logger.Config{
		Logger: zerolog.DefaultContextLogger,
		Next: func(c fiber.Ctx) bool {
			path := c.Path()

			return path == "/health" ||
				path == "/metrics" ||
				path == "/internal" ||
				strings.HasPrefix(path, "/internal/")
		},
	}))

	app.Use(prometheus.New(prometheus.Config{
		ServiceName:       c.Name,
		SkipURIs:          []string{"/health", "/internal/*"},
		SkipStatusClasses: []string{"4xx"},
	}))

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"data": fiber.Map{
				"status":    "ok",
				"timestamp": time.Now().Unix(),
			},
		})
	})

	return app
}

func Listen(
	ctx context.Context,
	app *fiber.App,
	c *configs.AppConfiguration,
	log *zerolog.Logger,
) error {
	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)

	log.Info().
		Str("address", addr).
		Msg("Server starting")

	go func() {
		<-ctx.Done()

		log.Info().Msg("Shutting down server gracefully")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			log.Error().
				Err(err).
				Msg("Error during shutdown")
			return
		}

		log.Info().Msg("Server stopped gracefully")
	}()

	if err := app.Listen(
		addr,
		fiber.ListenConfig{
			DisableStartupMessage: true,
		},
	); err != nil {
		log.Error().
			Err(err).
			Str("address", addr).
			Msg("Failed to start server")

		return err
	}

	return nil
}
