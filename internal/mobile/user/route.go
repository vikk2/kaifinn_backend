package user

import (
	// community
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
	)

type MobileUserRoute struct{
	Handler *MobileUserHandler
}

func NewMobileUserRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *MobileUserRoute{
	handler := NewMobileUserHandler(db_pool)
	
	v1 := app.Group("/api/v1/mobile", mw)
	users := v1.Group("/users")

	users.Get("/me", handler.ShowProfile)
	users.Put("/me", handler.UpdateProfile)
	users.Get("/search", handler.Search)
	users.Get("/by-username/:username", handler.ShowProfileByUsername)
	users.Get("/:id", handler.ShowPublicProfile)
	return &MobileUserRoute{
		Handler: handler,
	}
}

