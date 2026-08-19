// internal/mobile/upload/route.go
package upload

import (
	"github.com/gofiber/fiber/v3"
)

type MobileUploadRoute struct {
	Handler *UploadHandler
}

func NewMobileUploadRoute(app *fiber.App, mw fiber.Handler) *MobileUploadRoute {
	handler := NewUploadHandler()

	v1 := app.Group("/api/v1/mobile", mw)
	v1.Post("/upload/avatar", handler.UploadAvatar)
	v1.Post("/upload/post-image", handler.UploadPostImage)

	return &MobileUploadRoute{
		Handler: handler,
	}
}