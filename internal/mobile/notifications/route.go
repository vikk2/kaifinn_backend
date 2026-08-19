package notifications

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileNotificationRoute struct {
	Handler *MobileNotificationHandler
}

func NewMobileNotificationRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *MobileNotificationRoute {
	handler := NewMobileNotificationHandler(db_pool)

	v1 := app.Group("/api/v1/mobile", mw)
	notifications := v1.Group("/notifications")

	notifications.Get("/", handler.GetNotifications)
	// before "/read/:id", or "all" would be parsed as an id
	notifications.Post("/read-all", handler.MarkAllRead)
	notifications.Post("/read/:id", handler.MarkRead)
	notifications.Delete("/:id", handler.Delete)

	return &MobileNotificationRoute{Handler: handler}
}
