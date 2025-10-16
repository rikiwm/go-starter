package post

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"go-starter/config"
)

func RegisterRoutes(r fiber.Router, db *gorm.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	routes := r.Group("/posts")
	routes.Get("/", func(c *fiber.Ctx) error {
		rows, err := service.List()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(rows)
	})
	routes.Get("/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		p, err := service.FindByID(uint(id))
		if err != nil {
			return fiber.ErrNotFound
		}
		return c.JSON(p)
	})
	// create (only admin allowed) — but can be changed; here require admin
	routes.Post("/", func(c *fiber.Ctx) error {
		// role check
		role := c.Locals("role")
		if role == nil || role.(string) != "admin" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "admin only"})
		}
		userID := c.Locals("user_id").(uint)
		// parse form
		title := c.FormValue("title")
		content := c.FormValue("content")
		file, err := c.FormFile("image")
		var filePath string
		if err == nil && file != nil {
			cfg := config.Load()
			if _, err := os.Stat(cfg.UploadDir); os.IsNotExist(err) {
				os.MkdirAll(cfg.UploadDir, 0755)
			}
			ext := filepath.Ext(file.Filename)
			name := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
			filePath = filepath.Join(cfg.UploadDir, name)
			if err := c.SaveFile(file, filePath); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
		}
		p := &Post{UserID: userID, Title: title, Content: content, Image: filePath}
		if err := service.Create(p); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(p)
	})
	routes.Put("/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		p, err := service.FindByID(uint(id))
		if err != nil {
			return fiber.ErrNotFound
		}
		userID := c.Locals("user_id").(uint)
		role := c.Locals("role").(string)
		if err := service.CheckOwnerOrAdmin(p.UserID, userID, role); err != nil {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
		}
		// update fields
		if t := c.FormValue("title"); t != "" {
			p.Title = t
		}
		if ct := c.FormValue("content"); ct != "" {
			p.Content = ct
		}
		file, ferr := c.FormFile("image")
		if ferr == nil && file != nil {
			cfg := config.Load()
			if _, err := os.Stat(cfg.UploadDir); os.IsNotExist(err) {
				os.MkdirAll(cfg.UploadDir, 0755)
			}
			ext := filepath.Ext(file.Filename)
			name := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
			filePath := filepath.Join(cfg.UploadDir, name)
			if err := c.SaveFile(file, filePath); err == nil {
				// remove old if exists
				if p.Image != "" {
					os.Remove(p.Image)
				}
				p.Image = filePath
			}
		}
		if err := service.Update(p); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(p)
	})
	routes.Delete("/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		p, err := service.FindByID(uint(id))
		if err != nil {
			return fiber.ErrNotFound
		}
		userID := c.Locals("user_id").(uint)
		role := c.Locals("role").(string)
		if err := service.CheckOwnerOrAdmin(p.UserID, userID, role); err != nil {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
		}
		if p.Image != "" {
			os.Remove(p.Image)
		}
		if err := service.Delete(uint(id)); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.SendStatus(fiber.StatusNoContent)
	})
}
