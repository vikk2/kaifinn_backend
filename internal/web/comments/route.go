package comments

import (
	"kaifinn-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebCommentRoute struct {
	Handler *WebCommentHandler
}

func NewWebCommentRoute(app *fiber.App, db_pool *sqlx.DB) *WebCommentRoute{
	handler := NewWebCommentHandler(db_pool)
	comments := app.Group("/api/v1/web", middleware.NewMiddleWare())

	comments.Post("/posts/:id/comments", handler.CreateComment)
	comments.Get("/posts/:id/comments", handler.ShowComment)
	comments.Delete("/comment/:id", handler.DeleteComment)
	return &WebCommentRoute{
		Handler: handler,
	}
}