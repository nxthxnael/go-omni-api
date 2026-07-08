package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/nxthxnael/task-api-go/internal/service"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(us *service.UserService) *UserHandler {
	return &UserHandler{userService: us}
}

// Register handles HTTP POST for creating a user
func (h *UserHandler) Register(c *fiber.Ctx) error {
	// TODO: parse the incoming JSON data
	// TODO: Call h.userService.CreateUser(...)
	// TODO: Handle the error (like checking for service.ErrUserExists)
	return nil
}
