package articles

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebArticleRoute struct {
	Handler *WebArticleHandler
}

func NewWebArticleRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *WebArticleRoute {
	handler := NewWebArticleHandler(db_pool)

	v1 := app.Group("/api/v1/web", mw)
	articles := v1.Group("/articles")

	articles.Get("/", handler.ShowFeed)
	articles.Post("/", handler.CreateArticle)
	articles.Get("/:id", handler.ShowArticleDetail)
	articles.Put("/:id", handler.UpdateArticle)
	articles.Delete("/:id", handler.DeleteArticle)
	articles.Post("/:id/like", handler.ToggleLike)
	articles.Get("/:id/comments", handler.ShowComments)
	articles.Post("/:id/comments", handler.CreateComment)
	v1.Delete("/article-comments/:id", handler.DeleteComment)

	return &WebArticleRoute{
		Handler: handler,
	}
}
