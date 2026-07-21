package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/koderschol/vintarax/config"
	"github.com/koderschol/vintarax/internal/bootstrap"
)

func main() {
	cfg := config.Load()
	app := fiber.New()

	bootstrap.StartServer(app)
	bootstrap.StartFrontend(app)

	log.Fatal(app.Listen(cfg.APPAddr))
}
