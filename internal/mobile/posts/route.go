package posts

import (
	"kaifinn-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobilePostRoute struct{
	Handler *MobilePostHandler
}

func NewMobilePostRoute(app *fiber.App, db_pool *sqlx.DB) *MobilePostRoute{
	handler := NewMobilePostHandler(db_pool)
	v1 := app.Group("/api/v1/mobile", middleware.NewMiddleWare())
	posts := v1.Group("/posts")

	posts.Post("/create", handler.CreatePost)
	posts.Get("/", handler.GetFeed)
	posts.Get("/:id", handler.GetPostByID)
	posts.Delete("/delete/:id", handler.DeletePost)
	

	return &MobilePostRoute{
		Handler: handler,
	}
}