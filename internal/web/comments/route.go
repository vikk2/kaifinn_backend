package comments

import (

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebCommentRoute struct {
	Handler *WebCommentHandler
}

func NewWebCommentRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *WebCommentRoute{
	handler := NewWebCommentHandler(db_pool)
	comments := app.Group("/api/v1/web", mw)

	comments.Post("/posts/:id/comments", handler.CreateComment)
	comments.Get("/posts/:id/comments", handler.ShowComment)
	comments.Get("/comment/:id/replies", handler.ShowReplies)
	comments.Put("/comment/:id", handler.UpdateComment)
	comments.Delete("/comment/:id", handler.DeleteComment)
	return &WebCommentRoute{
		Handler: handler,
	}
}