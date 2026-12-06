package handlers

import (
	"errors"
	"time"

	"fiber-first-app/db"
	"fiber-first-app/models"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

// isUniqueViolation reports whether err is a Postgres unique-constraint
// error (SQLSTATE 23505), e.g. a duplicate email.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func badRequest(c *fiber.Ctx, msg string) error {
	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": msg})
}

// GetUsers - Get all users
func GetUsers(c *fiber.Ctx) error {
	logrus.Info("📥 Retrieving all users...")

	rows, err := db.Conn.Query(c.Context(), "SELECT id, name, email, created_at, updated_at FROM users ORDER BY id")
	if err != nil {
		logrus.Error("❌ Error querying database for users: ", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch users"})
	}
	defer rows.Close()

	users := []models.UserResponse{}
	for rows.Next() {
		var u models.UserResponse
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt); err != nil {
			logrus.Error("❌ Error scanning user row: ", err)
			return err
		}
		users = append(users, u)
	}
	logrus.Infof("✅ Successfully retrieved %d users.", len(users))
	return c.JSON(users)
}

// GetUserByID - Get a user by their ID
func GetUserByID(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return badRequest(c, err.Error())
	}
	logrus.Infof("📥 Retrieving user by ID: %d", id)

	row := db.Conn.QueryRow(c.Context(), "SELECT id, name, email, created_at, updated_at FROM users WHERE id=$1", id)

	var u models.UserResponse
	if err := row.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
		}
		logrus.Error("❌ Failed to fetch user: ", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch user"})
	}

	logrus.Infof("✅ Successfully retrieved user: %s", u.Name)
	return c.JSON(u)
}

// CreateUser - Create a new user
func CreateUser(c *fiber.Ctx) error {
	logrus.Info("📥 Creating a new user...")

	var u models.User

	// Parse the incoming request
	if err := c.BodyParser(&u); err != nil {
		logrus.Error("❌ Failed to parse request body: ", err)
		return badRequest(c, "Invalid input")
	}
	if err := validateUser(&u); err != nil {
		return badRequest(c, err.Error())
	}
	logrus.Infof("📥 Parsed user input: Name=%s, Email=%s", u.Name, u.Email)

	// Hash the password before saving
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		logrus.Error("❌ Failed to hash password: ", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to hash password"})
	}
	logrus.Info("🔐 Password hashed")

	// Set timestamps
	u.CreatedAt = time.Now()
	u.UpdatedAt = time.Now()
	logrus.Infof("🕒 Timestamps set: CreatedAt=%s, UpdatedAt=%s", u.CreatedAt.Format(time.RFC3339), u.UpdatedAt.Format(time.RFC3339))

	// Insert user into the database
	logrus.Info("📤 Inserting user into the database...")
	err = db.Conn.QueryRow(
		c.Context(),
		`INSERT INTO users(name, email, password, created_at, updated_at)
		 VALUES($1, $2, $3, $4, $5) RETURNING id`,
		u.Name, u.Email, string(hashedPassword), u.CreatedAt, u.UpdatedAt,
	).Scan(&u.ID)

	if err != nil {
		if isUniqueViolation(err) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Email is already registered"})
		}
		logrus.Error("❌ Failed to insert user into DB: ", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create user"})
	}
	logrus.Infof("✅ User inserted with ID: %d", u.ID)

	return c.Status(201).JSON(u.ToResponse())
}

// UpdateUser - Update user details
func UpdateUser(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return badRequest(c, err.Error())
	}
	logrus.Infof("📥 Updating user by ID: %d", id)

	var u models.User
	if err := c.BodyParser(&u); err != nil {
		logrus.Error("❌ Failed to parse request body: ", err)
		return badRequest(c, "Invalid input")
	}
	if err := validateUser(&u); err != nil {
		return badRequest(c, err.Error())
	}
	u.ID = id

	// Hash the password (if updating)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		logrus.Error("❌ Failed to hash password: ", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to hash password"})
	}
	logrus.Info("🔐 Password hashed for update")

	err = db.Conn.QueryRow(
		c.Context(),
		`UPDATE users SET name=$1, email=$2, password=$3, updated_at=NOW()
		 WHERE id=$4 RETURNING created_at, updated_at`,
		u.Name, u.Email, string(hashedPassword), u.ID,
	).Scan(&u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
		case isUniqueViolation(err):
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Email is already registered"})
		}
		logrus.Error("❌ Failed to update user: ", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update user"})
	}

	logrus.Infof("✅ Successfully updated user ID: %d", u.ID)
	return c.JSON(u.ToResponse())
}

// DeleteUser - Delete a user by their ID
func DeleteUser(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return badRequest(c, err.Error())
	}
	logrus.Infof("📥 Deleting user by ID: %d", id)

	tag, err := db.Conn.Exec(c.Context(), "DELETE FROM users WHERE id=$1", id)
	if err != nil {
		logrus.Error("❌ Failed to delete user: ", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete user"})
	}
	if tag.RowsAffected() == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	logrus.Infof("✅ Successfully deleted user ID: %d", id)
	return c.SendStatus(204) // No Content
}
