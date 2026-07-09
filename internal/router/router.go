package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/nxthxnael/task-api-go/internal/handler"
)

// SetupRouter wires up all the HTTP endpoints
func SetupRouter(app *fiber.App, userHandler *handler.UserHandler) {
	// create a route group for version 1 of my API
	v1 := app.Group("/api/v1")

	// the POST registration route that handles creating a new user
	v1.Post("/users/register", userHandler.Register)

	// the POST login route that handles authenticating a user
	v1.Post("/users/login", userHandler.Login)
}
