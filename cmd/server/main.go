package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/koderschol/vintarax/internal/bootstrap"
)

func main() {
	app := fiber.New()

	bootstrap.StartServer(app)

	log.Fatal(app.Listen(":3000"))
}
