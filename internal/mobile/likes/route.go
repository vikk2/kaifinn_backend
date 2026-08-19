package likes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileLikeRoute struct{
	Handler *MobileLikeHandler
}

func NewMobileLikeRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *MobileLikeRoute{
	handler := NewMobileLikeHandler(db_pool)
	like := app.Group("/api/v1/mobile", mw)

	like.Post("/posts/:id/like", handler.ToggleLike)
	like.Get("/posts/:id/likes", handler.ShowLikers)
	return &MobileLikeRoute{
		Handler: handler,
	}
}