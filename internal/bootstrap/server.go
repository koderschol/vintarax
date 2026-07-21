package bootstrap

import (
	"github.com/gofiber/fiber/v3"
	"github.com/koderschol/vintarax/internal/helloworld"
)

func StartServer(app *fiber.App) {
	helloController := helloworld.NewHelloWorld()

	app.Get("/api/hello", helloController.Hello)
}
