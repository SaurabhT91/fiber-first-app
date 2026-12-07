package main

import (
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"

	"fiber-first-app/db"
	"fiber-first-app/handlers"
	"fiber-first-app/routes"

	_ "fiber-first-app/docs" // Swagger docs

	fiberSwagger "github.com/swaggo/fiber-swagger" // Swagger middleware
)

// @title Fiber CRUD API
// @version 1.0
// @description A simple CRUD API built with Fiber, PostgreSQL, and AWS Cognito.
// @host localhost:3000
// @BasePath /api
func main() {
	setupLogging()
	logrus.Info("🔧 Starting application...")

	// Initialize DB
	db.InitDB()
	defer db.Conn.Close()

	// Create Fiber app
	app := fiber.New()

	// Health checks for Docker, load balancers and Kubernetes probes
	app.Get("/healthz", handlers.Liveness)
	app.Get("/readyz", handlers.Readiness)

	// Swagger endpoint
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	// Register routes
	routes.SetupRoutes(app)

	// Shut down cleanly on Ctrl+C or SIGTERM (sent by `docker stop` and
	// Kubernetes): stop accepting connections and let in-flight requests
	// finish before closing the DB pool.
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
		sig := <-quit
		logrus.Infof("🛑 Received %s, shutting down...", sig)
		if err := app.Shutdown(); err != nil {
			logrus.Errorf("❌ Shutdown error: %v", err)
		}
	}()

	addr := ":" + getEnv("PORT", "3000")
	logrus.Infof("🚀 Server is running at http://localhost%s", addr)
	if err := app.Listen(addr); err != nil {
		logrus.Fatalf("❌ Failed to start server: %v", err)
	}
	logrus.Info("👋 Server stopped")
}

// setupLogging logs to stdout, which is what containers expect. Set
// LOG_FILE to also write to a file when running directly on a machine.
func setupLogging() {
	logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	logrus.SetLevel(logrus.InfoLevel)
	logrus.SetOutput(os.Stdout)

	if path := os.Getenv("LOG_FILE"); path != "" {
		logFile, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
		if err != nil {
			log.Fatalf("❌ Failed to open log file: %v", err)
		}
		logrus.SetOutput(io.MultiWriter(os.Stdout, logFile))
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
