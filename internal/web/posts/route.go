package posts

import (
	"kaifinn-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebPostRoute struct{
	Handler *WebPostHandler
}

func NewWebPostRoute(app *fiber.App, db_pool *sqlx.DB) *WebPostRoute{
	handler := NewWebPostHandler(db_pool)
	v1 := app.Group("/api/v1/web", middleware.NewMiddleWare())
	posts := v1.Group("/posts")

	posts.Post("/create", handler.CreatePost)
	posts.Get("/", handler.GetFeed)
	posts.Get("/user/:id", handler.GetPostsByUser)
	posts.Get("/:id", handler.GetPostByID)
	posts.Delete("/delete/:id", handler.DeletePost)
	

	return &WebPostRoute{
		Handler: handler,
	}
}