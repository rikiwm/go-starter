package auth

import (
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"go-starter/config"
)

func RegisterRoutes(app *fiber.App, db *gorm.DB, cfg *config.Config) {
	repo := NewRepository(db)
	service := NewService(repo, cfg)

	app.Post("/register", func(c *fiber.Ctx) error {
		var body struct {
			Name     string `json:"name"`
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.BodyParser(&body); err != nil {
			return fiber.ErrBadRequest
		}
		user, err := service.Register(body.Name, body.Email, body.Password)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		// hide password
		user.Password = ""
		return c.JSON(user)
	})

	app.Post("/login", func(c *fiber.Ctx) error {
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.BodyParser(&body); err != nil {
			return fiber.ErrBadRequest
		}
		token, err := service.Login(body.Email, body.Password)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"token": token})
	})

	// helper to create an admin user quickly (dev only)
	app.Post("/seed-admin", func(c *fiber.Ctx) error {
		var body struct {
			Name     string `json:"name"`
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.BodyParser(&body); err != nil {
			return fiber.ErrBadRequest
		}
		// if exists update role
		u, err := repo.FindByEmail(body.Email)
		if err == nil {
			u.Role = "admin"
			repo.db.Save(u)
			u.Password = ""
			return c.JSON(u)
		}
		hash, _ := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
		nu := &User{Name: body.Name, Email: body.Email, Password: string(hash), Role: "admin"}
		if err := repo.Create(nu); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		nu.Password = ""
		return c.JSON(nu)
	})
}
