package handlers

import (
    "github.com/gofiber/fiber/v2"
    "todo-backend/database"
    "todo-backend/models"
)

func GetTasks(c *fiber.Ctx) error {
    var tasks []models.Task
    database.DB.Find(&tasks)
    return c.JSON(tasks)
}

func CreateTask(c *fiber.Ctx) error {
    task := new(models.Task)
    if err := c.BodyParser(task); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    database.DB.Create(&task)
    return c.JSON(task)
}

func UpdateTask(c *fiber.Ctx) error {
    id := c.Params("id")
    var task models.Task
    if err := database.DB.First(&task, id).Error; err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "Task not found"})
    }

    if err := c.BodyParser(&task); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    database.DB.Save(&task)
    return c.JSON(task)
}

func DeleteTask(c *fiber.Ctx) error {
    id := c.Params("id")
    if err := database.DB.Delete(&models.Task{}, id).Error; err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "Task not found"})
    }
    return c.SendStatus(204)
}
