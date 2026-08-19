package articles

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileArticleRoute struct {
	Handler *MobileArticleHandler
}

func NewMobileArticleRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *MobileArticleRoute {
	handler := NewMobileArticleHandler(db_pool)

	v1 := app.Group("/api/v1/mobile", mw)
	articles := v1.Group("/articles")

	articles.Get("/", handler.ShowFeed)
	articles.Get("/:id", handler.ShowArticleDetail)
	articles.Post("/:id/like", handler.ToggleLike)
	articles.Get("/:id/comments", handler.ShowComments)
	articles.Post("/:id/comments", handler.CreateComment)

	// :id ជា comment id ត្រង់នេះ មិនមែន article ទេ — ដូច្នេះវាដាច់ចេញពី group
	// ខាងលើ ដូចដែល comment លើ post ធ្វើដែរ
	v1.Delete("/article-comments/:id", handler.DeleteComment)

	return &MobileArticleRoute{
		Handler: handler,
	}
}
