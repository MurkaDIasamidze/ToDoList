package main

import (
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Todo model
type Todo struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title" gorm:"not null"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed" gorm:"default:false"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Request DTOs
type CreateTodoRequest struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
}

type UpdateTodoRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Completed   *bool   `json:"completed"`
}

var db *gorm.DB
var mu sync.RWMutex

func main() {
	// Initialize database
	initDB()

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
	})

	// Middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173, http://localhost:3000, http://127.0.0.1:5173",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Requested-With",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS, PATCH",
		AllowCredentials: true,
	}))

	// Routes
	setupRoutes(app)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081" // Changed from 8080 to 8081
	}
	log.Printf("Server starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func initDB() {
	var err error
	
	// Check for DATABASE_URL environment variable first (your connection string)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Fallback to your specific connection details
		dsn = "host=localhost user=postgres password=Murka7171 dbname=postgres port=4002 sslmode=disable"
		
		// You can still override with individual environment variables
		if dbHost := os.Getenv("DB_HOST"); dbHost != "" {
			dsn = "host=" + dbHost
		}
		if dbUser := os.Getenv("DB_USER"); dbUser != "" {
			dsn += " user=" + dbUser
		}
		if dbPassword := os.Getenv("DB_PASSWORD"); dbPassword != "" {
			dsn += " password=" + dbPassword
		}
		if dbName := os.Getenv("DB_NAME"); dbName != "" {
			dsn += " dbname=" + dbName
		}
		if dbPort := os.Getenv("DB_PORT"); dbPort != "" {
			dsn += " port=" + dbPort
		}
		dsn += " sslmode=disable"
	}

	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate
	err = db.AutoMigrate(&Todo{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database connected successfully!")
}

func setupRoutes(app *fiber.App) {
	api := app.Group("/api")
	
	api.Get("/todos", getTodos)
	api.Post("/todos", createTodo)
	api.Get("/todos/:id", getTodoByID)
	api.Put("/todos/:id", updateTodo)
	api.Delete("/todos/:id", deleteTodo)
}

// Get all todos with goroutine for concurrent processing
func getTodos(c *fiber.Ctx) error {
	var todos []Todo
	
	// Use goroutine for database operation
	done := make(chan error, 1)
	go func() {
		mu.RLock()
		defer mu.RUnlock()
		
		result := db.Order("created_at DESC").Find(&todos)
		done <- result.Error
	}()
	
	// Wait for goroutine to complete
	if err := <-done; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch todos",
		})
	}
	
	return c.JSON(fiber.Map{
		"data":  todos,
		"count": len(todos),
	})
}

// Create new todo
func createTodo(c *fiber.Ctx) error {
	var req CreateTodoRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	
	if req.Title == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Title is required",
		})
	}
	
	todo := Todo{
		Title:       req.Title,
		Description: req.Description,
		Completed:   false,
	}
	
	// Use goroutine for database operation
	done := make(chan error, 1)
	go func() {
		mu.Lock()
		defer mu.Unlock()
		
		result := db.Create(&todo)
		done <- result.Error
	}()
	
	if err := <-done; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to create todo",
		})
	}
	
	return c.Status(201).JSON(fiber.Map{
		"data":    todo,
		"message": "Todo created successfully",
	})
}

// Get todo by ID
func getTodoByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid todo ID",
		})
	}
	
	var todo Todo
	
	// Use goroutine for database operation
	done := make(chan error, 1)
	go func() {
		mu.RLock()
		defer mu.RUnlock()
		
		result := db.First(&todo, id)
		done <- result.Error
	}()
	
	if err := <-done; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{
				"error": "Todo not found",
			})
		}
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch todo",
		})
	}
	
	return c.JSON(fiber.Map{
		"data": todo,
	})
}

// Update todo
func updateTodo(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid todo ID",
		})
	}
	
	var req UpdateTodoRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	
	var todo Todo
	
	// Use goroutine for database operations
	done := make(chan error, 1)
	go func() {
		mu.Lock()
		defer mu.Unlock()
		
		// First check if todo exists
		if result := db.First(&todo, id); result.Error != nil {
			done <- result.Error
			return
		}
		
		// Update fields if provided
		updates := make(map[string]interface{})
		if req.Title != nil {
			updates["title"] = *req.Title
		}
		if req.Description != nil {
			updates["description"] = *req.Description
		}
		if req.Completed != nil {
			updates["completed"] = *req.Completed
		}
		
		if len(updates) > 0 {
			result := db.Model(&todo).Updates(updates)
			done <- result.Error
		} else {
			done <- nil
		}
	}()
	
	if err := <-done; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{
				"error": "Todo not found",
			})
		}
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to update todo",
		})
	}
	
	return c.JSON(fiber.Map{
		"data":    todo,
		"message": "Todo updated successfully",
	})
}

// Delete todo
func deleteTodo(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid todo ID",
		})
	}
	
	// Use goroutine for database operation
	done := make(chan error, 1)
	go func() {
		mu.Lock()
		defer mu.Unlock()
		
		result := db.Delete(&Todo{}, id)
		if result.RowsAffected == 0 {
			done <- gorm.ErrRecordNotFound
		} else {
			done <- result.Error
		}
	}()
	
	if err := <-done; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{
				"error": "Todo not found",
			})
		}
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to delete todo",
		})
	}
	
	return c.JSON(fiber.Map{
		"message": "Todo deleted successfully",
	})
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