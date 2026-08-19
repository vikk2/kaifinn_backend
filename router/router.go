package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/static"
)


const maxUploadSize = 100 * 1024 * 1024

func New() *fiber.App{
	f := fiber.New(fiber.Config{
		BodyLimit: maxUploadSize,
	})

	f.Use(logger.New())
	f.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Content-Type", "Accept-Language", "Origin", "Accept", "Authorization"},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"},
	}))

	f.Use("/uploads", static.New("./uploads", static.Config{ByteRange: true})) // byteRange is needed for video streaming for seekable and playable

	return f
}