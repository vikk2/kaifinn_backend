package share

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileShareRoute struct {
	Handler *MobileShareHandler
}

func NewMobileShareRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *MobileShareRoute {
	handler := NewMobileShareHandler(db_pool)
	share := app.Group("/api/v1/mobile", mw)

	share.Post("/posts/:id/share", handler.RecordShare)
	share.Delete("/posts/:id/share", handler.UnshareFromProfile)
	share.Get("/users/:id/shares", handler.ShowProfileShares)

	return &MobileShareRoute{
		Handler: handler,
	}
}
