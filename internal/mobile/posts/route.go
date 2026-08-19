package posts

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobilePostRoute struct {
	Handler *MobilePostHandler
}

func NewMobilePostRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *MobilePostRoute {
	handler := NewMobilePostHandler(db_pool)
	v1 := app.Group("/api/v1/mobile", mw)
	posts := v1.Group("/posts")

	posts.Post("/create", handler.CreatePost)
	posts.Get("/", handler.GetFeed)
	posts.Get("/following", handler.GetFollowingFeed)
	// ត្រូវតែមុន "/:id" បើមិនដូច្នេះ "user" នឹងចាប់ជា id
	posts.Get("/user/:id", handler.GetPostsByUser)
	posts.Get("/:id", handler.GetPostByID)
	posts.Put("/update/:id", handler.UpdatePost)
	posts.Delete("/delete/:id", handler.DeletePost)

	return &MobilePostRoute{
		Handler: handler,
	}
}
