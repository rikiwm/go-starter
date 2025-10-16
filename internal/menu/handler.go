package menu

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RegisterRoutes(r fiber.Router, db *gorm.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	routes := r.Group("/menus")

	routes.Get("/", func(c *fiber.Ctx) error {
		rows, err := service.List()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(rows)
	})

	routes.Get("/tree", func(c *fiber.Ctx) error {
		rows, err := service.List()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(service.BuildTree(rows))
	})

	routes.Get("/:id", func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil {
			return fiber.ErrBadRequest
		}
		m, err := service.FindByID(uint(id))
		if err != nil {
			return fiber.ErrNotFound
		}
		return c.JSON(m)
	})

	routes.Post("/", func(c *fiber.Ctx) error {
		var body struct {
			ParentID *uint  `json:"parent_id"`
			Name     string `json:"name"`
			Path     string `json:"path"`
			Icon     string `json:"icon"`
			Order    int    `json:"order"`
		}
		if err := c.BodyParser(&body); err != nil {
			return fiber.ErrBadRequest
		}
		m := &Menu{ParentID: body.ParentID, Name: body.Name, Path: body.Path, Icon: body.Icon, Order: body.Order}
		if err := service.Create(m); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(m)
	})

	routes.Put("/:id", func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil {
			return fiber.ErrBadRequest
		}
		m, err := service.FindByID(uint(id))
		if err != nil {
			return fiber.ErrNotFound
		}
		var body struct {
			ParentID *uint  `json:"parent_id"`
			Name     string `json:"name"`
			Path     string `json:"path"`
			Icon     string `json:"icon"`
			Order    int    `json:"order"`
		}
		if err := c.BodyParser(&body); err != nil {
			return fiber.ErrBadRequest
		}
		m.ParentID = body.ParentID
		if body.Name != "" {
			m.Name = body.Name
		}
		if body.Path != "" {
			m.Path = body.Path
		}
		if body.Icon != "" {
			m.Icon = body.Icon
		}
		m.Order = body.Order
		if err := service.Update(m); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(m)
	})

	routes.Delete("/:id", func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil {
			return fiber.ErrBadRequest
		}
		if err := service.Delete(uint(id)); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.SendStatus(fiber.StatusNoContent)
	})
}
