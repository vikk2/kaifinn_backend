package likes

import (
	"kaifinn-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileLikeRoute struct{
	Handler *MobileLikeHandler
}

func NewMobileLikeRoute(app *fiber.App, db_pool *sqlx.DB) *MobileLikeRoute{
	handler := NewMobileLikeHandler(db_pool)
	like := app.Group("/api/v1/mobile", middleware.NewMiddleWare())

	like.Post("/posts/:id/like", handler.ToggleLike)
	return &MobileLikeRoute{
		Handler: handler,
	}
}