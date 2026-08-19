package follows

import (

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebFollowRoute struct {
	Handler *WebFollowHandler
}

func NewWebFollowRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *WebFollowRoute {
	handler := NewWebFollowHandler(db_pool)
	follow := app.Group("/api/v1/web", mw)

	follow.Post("/users/:id/follow", handler.ToggleFollow)
	follow.Get("/users/:id/followers", handler.ShowFollowers)
	follow.Get("/users/:id/following", handler.ShowFollowing)
	follow.Get("/users/:id/follow-stats", handler.ShowStats)

	return &WebFollowRoute{
		Handler: handler,
	}
}
