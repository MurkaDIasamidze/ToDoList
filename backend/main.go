package main

import (
    "github.com/gofiber/fiber/v2"
    "todo-backend/database"
    "todo-backend/routes"
)

func main() {
    app := fiber.New()
    database.Connect()

    routes.TaskRoutes(app)

    app.Listen(":8000")
}
