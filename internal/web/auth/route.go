package auth

import (
	// community package
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
)

type WebAuthRoute struct{

}

func NewWebAuthRoute(app *fiber.App, db_pool *sqlx.DB, rdb *redis.Client, mw fiber.Handler) *WebAuthRoute{
	handler := NewWebAuthHandler(db_pool, rdb)
	app.Post("/api/v1/web/auth/register", handler.Register)
	app.Post("/api/v1/web/auth/login", handler.Login)
	app.Post("/api/v1/web/auth/logout", mw, handler.Logout)
	return &WebAuthRoute{}
}
