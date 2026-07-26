package auth

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebAuthRoute struct{

}

func NewWebAuthRoute(app *fiber.App, db_pool *sqlx.DB) *WebAuthRoute{
	handler := NewWebAuthHandler(db_pool)
	app.Post("/api/v1/web/auth/register", handler.Register)
	app.Post("/api/v1/web/auth/login", handler.Login)
	return &WebAuthRoute{}
}
