package posts

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebPostRoute struct {
	Handler *WebPostHandler
}

func NewWebPostRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *WebPostRoute {
	handler := NewWebPostHandler(db_pool)
	v1 := app.Group("/api/v1/web", mw)
	posts := v1.Group("/posts")

	posts.Post("/create", handler.CreatePost)
	posts.Get("/", handler.GetFeed)
	posts.Get("/following", handler.GetFollowingFeed)
	posts.Get("/user/:id", handler.GetPostsByUser)
	// Before "/:id", or Fiber matches "locations" as a post id.
	posts.Get("/locations", handler.SearchLocations)
	posts.Get("/trending", handler.TrendingTags)
	posts.Get("/:id", handler.GetPostByID)
	posts.Put("/update/:id", handler.UpdatePost)
	posts.Delete("/delete/:id", handler.DeletePost)

	return &WebPostRoute{
		Handler: handler,
	}
}
