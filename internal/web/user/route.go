package user

import (
	// community
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
	
)

type WebUserRoute struct{
	Handler *WebUserHandler
}

func NewWebUserRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *WebUserRoute{
	handler := NewWebUserHandler(db_pool)
	
	v1 := app.Group("/api/v1/web", mw)
	users := v1.Group("/users")

	users.Get("/me", handler.ShowProfile)
	users.Put("/me", handler.UpdateProfile)
	users.Get("/suggestions", handler.Suggestions)
	users.Get("/search", handler.Search)
	users.Get("/by-username/:username", handler.ShowProfileByUsername)
	users.Get("/:id", handler.ShowPublicProfile)
	return &WebUserRoute{
		Handler: handler,
	}
}

