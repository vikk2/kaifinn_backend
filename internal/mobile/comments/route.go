package comments

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileCommentRoute struct {
	Handler *MobileCommentHandler
}

func NewMobileCommentRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *MobileCommentRoute{
	handler := NewMobileCommentHandler(db_pool)
	comments := app.Group("/api/v1/mobile", mw)

	comments.Post("/posts/:id/comments", handler.CreateComment)
	comments.Get("/posts/:id/comments", handler.ShowComment)
	comments.Get("/comment/:id/replies", handler.ShowReplies)
	comments.Delete("/comment/:id", handler.DeleteComment)
	return &MobileCommentRoute{
		Handler: handler,
	}
}