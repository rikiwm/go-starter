package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"go-starter/config"
	"go-starter/internal/auth"
	"go-starter/internal/database"
	"go-starter/internal/menu"
	"go-starter/internal/middleware"
	"go-starter/internal/post"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found, reading environment variables")
	}

	cfg := config.Load()
	db, err := database.NewMySQL(cfg)
	if err != nil {
		log.Fatalf("failed connect db: %v", err)
	}

	// Auto migrate
	db.AutoMigrate(&auth.User{}, &post.Post{}, &menu.Menu{})

	app := fiber.New()

	// public auth routes
	auth.RegisterRoutes(app, db, cfg)

	// group protected
	api := app.Group("/api", middleware.JWTMiddleware(cfg))
	post.RegisterRoutes(api, db)
	menu.RegisterRoutes(api, db)

	port := cfg.Port
	if port == "" {
		port = "8000"
	}
	log.Printf("listening on :%s", port)
	log.Fatal(app.Listen(":" + port))
}
