package handlers

import (
	"context"
	"time"

	"fiber-first-app/db"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

// Liveness reports that the process is up and serving requests.
// It never touches the database, so a slow DB won't get the app restarted.
func Liveness(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

// Readiness reports whether the app can serve traffic, i.e. whether
// PostgreSQL answers a ping within 2 seconds. Load balancers and
// Kubernetes stop routing to the app while this returns 503.
func Readiness(c *fiber.Ctx) error {
	if db.Conn == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "unavailable", "database": "not initialised"})
	}

	ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
	defer cancel()

	if err := db.Conn.Ping(ctx); err != nil {
		logrus.Warn("⚠️ Readiness check failed: ", err)
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "unavailable", "database": "unreachable"})
	}
	return c.JSON(fiber.Map{"status": "ok", "database": "ok"})
}
