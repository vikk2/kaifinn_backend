package likes

import (
	"kaifinn-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebLikeRoute struct{
	Handler *WebLikeHandler
}

func NewWebLikeRoute(app *fiber.App, db_pool *sqlx.DB) *WebLikeRoute{
	handler := NewWebLikeHandler(db_pool)
	like := app.Group("/api/v1/web", middleware.NewMiddleWare())

	like.Post("/posts/:id/like", handler.ToggleLike)
	return &WebLikeRoute{
		Handler: handler,
	}
}