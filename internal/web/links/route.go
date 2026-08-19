package links

import (
	"github.com/gofiber/fiber/v3"
)

type WebLinkRoute struct {
	Handler *LinkHandler
}

func NewWebLinkRoute(app *fiber.App, mw fiber.Handler) *WebLinkRoute {
	handler := NewLinkHandler()

	v1 := app.Group("/api/v1/web", mw)
	v1.Get("/link-preview", handler.GetPreview)

	return &WebLinkRoute{
		Handler: handler,
	}
}
