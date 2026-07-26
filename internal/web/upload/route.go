// internal/web/upload/route.go
package upload

import (
	"kaifinn-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
)

type WebUploadRoute struct {
	Handler *UploadHandler
}

func NewWebUploadRoute(app *fiber.App) *WebUploadRoute {
	handler := NewUploadHandler()

	v1 := app.Group("/api/v1/web", middleware.NewMiddleWare())
	v1.Post("/upload/avatar", handler.UploadAvatar)
	v1.Post("/upload/post-image", handler.UploadPostImage)

	return &WebUploadRoute{
		Handler: handler,
	}
}