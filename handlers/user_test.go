package handlers

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"fiber-first-app/models"

	"github.com/gofiber/fiber/v2"
)

func TestValidateUser(t *testing.T) {
	tests := []struct {
		name    string
		user    models.User
		wantErr string
	}{
		{"valid", models.User{Name: "Asha", Email: "asha@example.com", Password: "s3cretpass"}, ""},
		{"trims and lowercases", models.User{Name: "  Asha ", Email: " Asha@Example.COM ", Password: "s3cretpass"}, ""},
		{"missing name", models.User{Name: "  ", Email: "asha@example.com", Password: "s3cretpass"}, "name is required"},
		{"name too long", models.User{Name: strings.Repeat("a", 101), Email: "asha@example.com", Password: "s3cretpass"}, "name must be at most 100 characters"},
		{"missing email", models.User{Name: "Asha", Password: "s3cretpass"}, "email is required"},
		{"bad email", models.User{Name: "Asha", Email: "not-an-email", Password: "s3cretpass"}, "email is not valid"},
		{"display-name email", models.User{Name: "Asha", Email: "Asha <asha@example.com>", Password: "s3cretpass"}, "email is not valid"},
		{"short password", models.User{Name: "Asha", Email: "asha@example.com", Password: "short"}, "password must be at least 8 characters"},
		{"password over bcrypt limit", models.User{Name: "Asha", Email: "asha@example.com", Password: strings.Repeat("p", 73)}, "password must be at most 72 bytes"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := tt.user
			err := validateUser(&u)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tt.wantErr {
				t.Fatalf("validateUser() error = %q, want %q", got, tt.wantErr)
			}
		})
	}
}

func TestValidateUserNormalises(t *testing.T) {
	u := models.User{Name: "  Asha ", Email: " Asha@Example.COM ", Password: "s3cretpass"}
	if err := validateUser(&u); err != nil {
		t.Fatal(err)
	}
	if u.Name != "Asha" || u.Email != "asha@example.com" {
		t.Fatalf("got name=%q email=%q", u.Name, u.Email)
	}
}

func TestParseID(t *testing.T) {
	for _, raw := range []string{"abc", "0", "-3", "1.5", ""} {
		if _, err := parseID(raw); err == nil {
			t.Errorf("parseID(%q) should fail", raw)
		}
	}
	if id, err := parseID("42"); err != nil || id != 42 {
		t.Errorf("parseID(\"42\") = %d, %v", id, err)
	}
}

// These requests are rejected before any database call, so they run
// without Postgres.
func TestHandlersRejectBadInput(t *testing.T) {
	app := fiber.New()
	app.Get("/api/users/:id", GetUserByID)
	app.Post("/api/users", CreateUser)
	app.Put("/api/users/:id", UpdateUser)
	app.Delete("/api/users/:id", DeleteUser)

	tests := []struct {
		name, method, path, body, wantBody string
	}{
		{"get with non-numeric id", "GET", "/api/users/abc", "", "id must be a positive integer"},
		{"delete with zero id", "DELETE", "/api/users/0", "", "id must be a positive integer"},
		{"create with malformed JSON", "POST", "/api/users", `{"name":`, "Invalid input"},
		{"create with bad email", "POST", "/api/users", `{"name":"Asha","email":"nope","password":"s3cretpass"}`, "email is not valid"},
		{"create with short password", "POST", "/api/users", `{"name":"Asha","email":"asha@example.com","password":"x"}`, "password must be at least 8 characters"},
		{"update with bad id", "PUT", "/api/users/xyz", `{"name":"Asha","email":"asha@example.com","password":"s3cretpass"}`, "id must be a positive integer"},
		{"update with missing name", "PUT", "/api/users/1", `{"email":"asha@example.com","password":"s3cretpass"}`, "name is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != fiber.StatusBadRequest {
				t.Fatalf("status = %d, want 400", resp.StatusCode)
			}
			body, _ := io.ReadAll(resp.Body)
			if !strings.Contains(string(body), tt.wantBody) {
				t.Fatalf("body = %s, want it to contain %q", body, tt.wantBody)
			}
		})
	}
}
