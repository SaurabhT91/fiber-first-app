package handlers

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestHealthEndpoints(t *testing.T) {
	app := fiber.New()
	app.Get("/healthz", Liveness)
	app.Get("/readyz", Readiness)

	tests := []struct {
		path string
		want int
	}{
		{"/healthz", fiber.StatusOK},
		// No database is initialised in unit tests, so the app is not ready.
		{"/readyz", fiber.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		resp, err := app.Test(httptest.NewRequest("GET", tt.path, nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != tt.want {
			t.Errorf("GET %s = %d, want %d", tt.path, resp.StatusCode, tt.want)
		}
	}
}
