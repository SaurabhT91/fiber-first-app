package handlers

import (
	"errors"
	"net/mail"
	"strconv"
	"strings"

	"fiber-first-app/models"
)

const (
	minPasswordLen = 8
	// bcrypt ignores everything after 72 bytes, so reject longer passwords
	// instead of silently truncating them.
	maxPasswordLen = 72
	maxNameLen     = 100
)

// validateUser trims and checks a create/update request body.
func validateUser(u *models.User) error {
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))

	if u.Name == "" {
		return errors.New("name is required")
	}
	if len(u.Name) > maxNameLen {
		return errors.New("name must be at most 100 characters")
	}
	if u.Email == "" {
		return errors.New("email is required")
	}
	if addr, err := mail.ParseAddress(u.Email); err != nil || addr.Address != u.Email {
		return errors.New("email is not valid")
	}
	if len(u.Password) < minPasswordLen {
		return errors.New("password must be at least 8 characters")
	}
	if len(u.Password) > maxPasswordLen {
		return errors.New("password must be at most 72 bytes")
	}
	return nil
}

// parseID reads a positive integer user ID from a route parameter.
func parseID(raw string) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, errors.New("id must be a positive integer")
	}
	return id, nil
}
