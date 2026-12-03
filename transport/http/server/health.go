package server

import (
	"time"

	"github.com/gofiber/fiber/v3"
)

func Health(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"data": fiber.Map{
			"status":    "ok",
			"timestamp": time.Now().Unix(),
		},
	})
}
