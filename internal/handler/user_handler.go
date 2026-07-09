package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/nxthxnael/task-api-go/internal/service"
)

type UserHandler struct {
	userService *service.UserService
}

// RegisterRequest defines the expected JSON input payload
type RegisterRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

// LoginRequest defines the expected JSON input payload
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func NewUserHandler(us *service.UserService) *UserHandler {
	return &UserHandler{userService: us}
}

// Register handles HTTP POST for creating a user
func (h *UserHandler) Register(c *fiber.Ctx) error {
	// create an empty instance of our request structure
	var req RegisterRequest

	// parse the incoming JSON data
	if err := c.BodyParser(&req); err != nil {
		// returning an error when there's something wrong with the payload
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	input := service.CreateUserInput{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  req.Password,
	}

	// delegate the execution to my service layer
	newUser, err := h.userService.CreateUser(
		c.Context(), input,
	)

	// handle the error, like checking for service.ErrUserExists and server errors
	if err != nil {
		if errors.Is(err, service.ErrUserExists) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to register user",
		})
	}

	// return the 201 Created success status along with the user data
	return c.Status(fiber.StatusCreated).JSON(newUser)
}

// Login method handles HTTP POST for user login
func (h *UserHandler) Login(c *fiber.Ctx) error {
	// add instance of our request structure
	var req LoginRequest

	// parse incoming JSON body into the req struct
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	input := service.LoginUserInput{
		Email:    req.Email,
		Password: req.Password,
	}

	// call the service layer to authenticate
	u, err := h.userService.AuthenticateUser(c.Context(), input)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// if successful , return the user with a 200 OK status
	return c.Status(fiber.StatusOK).JSON(u)
}
