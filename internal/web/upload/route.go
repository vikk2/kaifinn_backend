// internal/web/upload/route.go
package upload

import (

	"github.com/gofiber/fiber/v3"
)

type WebUploadRoute struct {
	Handler *UploadHandler
}

func NewWebUploadRoute(app *fiber.App, mw fiber.Handler) *WebUploadRoute {
	handler := NewUploadHandler()

	v1 := app.Group("/api/v1/web", mw)
	v1.Post("/upload/avatar", handler.UploadAvatar)
	v1.Post("/upload/post-image", handler.UploadPostImage)
	v1.Post("/upload/article-image", handler.UploadArticleImage)

	return &WebUploadRoute{
		Handler: handler,
	}
}