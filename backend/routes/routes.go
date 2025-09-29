package routes

import (
	"todo-app/handlers"

	"github.com/gofiber/fiber/v2"
)

// SetupRoutes configures all the application routes
func SetupRoutes(app *fiber.App) {
	// API group
	api := app.Group("/api")
	
	// Todo routes
	api.Get("/todos", handlers.GetTodos)           // GET /api/todos - Get all todos
	api.Post("/todos", handlers.CreateTodo)        // POST /api/todos - Create new todo
	api.Get("/todos/:id", handlers.GetTodoByID)    // GET /api/todos/:id - Get todo by ID
	api.Put("/todos/:id", handlers.UpdateTodo)     // PUT /api/todos/:id - Update todo
	api.Delete("/todos/:id", handlers.DeleteTodo)  // DELETE /api/todos/:id - Delete todo
	
	// Health check route
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Todo API is running",
		})
	})
}