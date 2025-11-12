package main

import (
	"fmt"
	"log"
	"menu-management-api/internal/config"
	"menu-management-api/internal/database"
	"menu-management-api/internal/handler"
	"menu-management-api/internal/middleware"
	"menu-management-api/internal/repository"
	"menu-management-api/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"

	_ "menu-management-api/docs"
)

// @title Menu Management API
// @version 1.0
// @description RESTful API for managing hierarchical menu structures
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@menuapi.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:3000
// @BasePath /
// @schemes http https
func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	db, err := database.Connect(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize repository, service, and handler
	menuRepo := repository.NewMenuRepository(db)
	menuService := service.NewMenuService(menuRepo)
	menuHandler := handler.NewMenuHandler(menuService)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "Menu Management API",
		ErrorHandler: customErrorHandler,
	})

	// Middleware
	app.Use(middleware.Logger())
	app.Use(middleware.CORS())
	app.Use(middleware.Recover())

	// Swagger documentation
	app.Get("/swagger/*", swagger.HandlerDefault)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"message": "Server is running",
		})
	})

	// API routes
	api := app.Group("/api")
	
	// Menu routes
	menus := api.Group("/menus")
	menus.Get("/", menuHandler.GetAllMenus)
	menus.Get("/:id", menuHandler.GetMenuByID)
	menus.Post("/", menuHandler.CreateMenu)
	menus.Put("/:id", menuHandler.UpdateMenu)
	menus.Delete("/:id", menuHandler.DeleteMenu)
	menus.Patch("/:id/move", menuHandler.MoveMenu)
	menus.Patch("/:id/reorder", menuHandler.ReorderMenu)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	log.Printf("Swagger documentation available at http://localhost%s/swagger/", addr)
	
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"error":   message,
		"message": err.Error(),
	})
}

