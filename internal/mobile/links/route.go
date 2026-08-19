// internal/mobile/links/route.go
package links

import (
	"github.com/gofiber/fiber/v3"
)

type MobileLinkRoute struct {
	Handler *LinkHandler
}

func NewMobileLinkRoute(app *fiber.App, mw fiber.Handler) *MobileLinkRoute {
	handler := NewLinkHandler()

	// behind the session middleware: this makes the server fetch a URL on
	// request, which is not something to leave open to anonymous callers
	v1 := app.Group("/api/v1/mobile", mw)
	v1.Get("/link-preview", handler.GetPreview)

	return &MobileLinkRoute{
		Handler: handler,
	}
}
