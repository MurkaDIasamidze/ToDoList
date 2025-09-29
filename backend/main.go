package main

import (
	"log"
	"os"
	"todo-app/config"
	"todo-app/middleware"
	"todo-app/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Initialize database
	config.InitDatabase()

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
	})

	// Setup middleware
	middleware.SetupCORS(app)

	// Setup routes
	routes.SetupRoutes(app)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081" // Changed from 8080 to 8081
	}
	log.Printf("Server starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

// Error handler
func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	
	return c.Status(code).JSON(fiber.Map{
		"error": err.Error(),
	})
}