package comments

import (
	"kaifinn-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileCommentRoute struct {
	Handler *MobileCommentHandler
}

func NewMobileCommentRoute(app *fiber.App, db_pool *sqlx.DB) *MobileCommentRoute{
	handler := NewMobileCommentHandler(db_pool)
	comments := app.Group("/api/v1/mobile", middleware.NewMiddleWare())

	comments.Post("/posts/:id/comments", handler.CreateComment)
	comments.Get("/posts/:id/comments", handler.ShowComment)
	comments.Delete("/comment/:id", handler.DeleteComment)
	return &MobileCommentRoute{
		Handler: handler,
	}
}