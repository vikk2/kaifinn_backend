package user

import (
	// community
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
	
	// internal
	"kaifinn-api/pkg/middleware"
)

type WebUserRoute struct{
	Handler *WebUserHandler
}

func NewWebUserRoute(app *fiber.App, db_pool *sqlx.DB) *WebUserRoute{
	handler := NewWebUserHandler(db_pool)
	
	v1 := app.Group("/api/v1/web", middleware.NewMiddleWare())
	users := v1.Group("/users")

	users.Get("/me", handler.ShowProfile)
	users.Put("/me", handler.UpdateProfile)
	// មុន "/:id" ព្រោះ "suggestions" នឹងត្រូវ match ជា id
	users.Get("/suggestions", handler.Suggestions)
	users.Get("/:id", handler.ShowPublicProfile)
	return &WebUserRoute{
		Handler: handler,
	}
}

