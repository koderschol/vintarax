package helloworld

import "github.com/gofiber/fiber/v3"

type HelloController interface {
	Hello(c fiber.Ctx) error
}

type helloController struct {
}

func NewHelloController() HelloController {
	return &helloController{}
}

func (m *helloController) Hello(c fiber.Ctx) error {
	return c.Status(200).SendString("Hello World!")
}
