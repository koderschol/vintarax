package bootstrap

import (
	"io/fs"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/koderschol/vintarax/frontend"
)

func StartFrontend(app *fiber.App) {
	clientFS, err := fs.Sub(frontend.Web, ".output/public")
	if err != nil {
		log.Fatal(err)
	}

	app.Get("/*", static.New("", static.Config{
		FS: clientFS,
	}))
}
