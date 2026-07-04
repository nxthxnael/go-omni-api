package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/nxthxnael/task-api-go/ent"
)

func setupRoutes(app *fiber.App, client *ent.Client) {
	app.Get("/", func(c *fiber.Ctx) error {
		// check if database client is missing
		if client == nil {
			return c.Status(500).SendString("Database connection failed!")
		}
		// return success message if it exists
		return c.SendString("Tak API connected!")
	})
}

func main() {

	app := fiber.New()

	//read the database URL from .env variables
	dbURL := os.Getenv("MIGRATION_URL")
	if dbURL == "" {
		log.Fatal("MIGRATION_URL environment variable is not set")
	}

	// connecting to the database before server starts listening
	client, err := ent.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("failed opening connection to postgres: %v", err)
	}
	defer client.Close()

	//connects our server to our URLs/routes
	setupRoutes(app, client)

	//check environment variables for custom port, then use backup if empty
	port := os.Getenv("PORT")

	if port == "" {
		port = ":3030"
	}

	app.Listen(port) // start the server and listen for traffic
}
