package handlers

import (
	"strconv"
	"sync"
	"todo-app/config"
	"todo-app/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

var mu sync.RWMutex

// GetTodos retrieves all todos with goroutine for concurrent processing
func GetTodos(c *fiber.Ctx) error {
	var todos []models.Todo
	
	// Use goroutine for database operation
	done := make(chan error, 1)
	go func() {
		mu.RLock()
		defer mu.RUnlock()
		
		result := config.GetDB().Order("created_at DESC").Find(&todos)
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

// CreateTodo creates a new todo item
func CreateTodo(c *fiber.Ctx) error {
	var req models.CreateTodoRequest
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
	
	todo := models.Todo{
		Title:       req.Title,
		Description: req.Description,
		Completed:   false,
	}
	
	// Use goroutine for database operation
	done := make(chan error, 1)
	go func() {
		mu.Lock()
		defer mu.Unlock()
		
		result := config.GetDB().Create(&todo)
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

// GetTodoByID retrieves a specific todo by ID
func GetTodoByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid todo ID",
		})
	}
	
	var todo models.Todo
	
	// Use goroutine for database operation
	done := make(chan error, 1)
	go func() {
		mu.RLock()
		defer mu.RUnlock()
		
		result := config.GetDB().First(&todo, id)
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

// UpdateTodo updates an existing todo item
func UpdateTodo(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid todo ID",
		})
	}
	
	var req models.UpdateTodoRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	
	var todo models.Todo
	
	// Use goroutine for database operations
	done := make(chan error, 1)
	go func() {
		mu.Lock()
		defer mu.Unlock()
		
		// First check if todo exists
		if result := config.GetDB().First(&todo, id); result.Error != nil {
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
			result := config.GetDB().Model(&todo).Updates(updates)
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

// DeleteTodo removes a todo item
func DeleteTodo(c *fiber.Ctx) error {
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
		
		result := config.GetDB().Delete(&models.Todo{}, id)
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