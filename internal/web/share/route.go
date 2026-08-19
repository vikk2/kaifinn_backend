package share

import (

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebShareRoute struct {
	Handler *WebShareHandler
}

func NewWebShareRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *WebShareRoute {
	handler := NewWebShareHandler(db_pool)
	share := app.Group("/api/v1/web", mw)

	share.Post("/posts/:id/share", handler.RecordShare)
	share.Delete("/posts/:id/share", handler.UnshareFromProfile)
	share.Get("/users/:id/shares", handler.ShowProfileShares)

	return &WebShareRoute{
		Handler: handler,
	}
}
