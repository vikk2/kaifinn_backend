package auth

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileAuthRoute struct{

}

func NewMobileAuthRoute(app *fiber.App, db_pool *sqlx.DB) *MobileAuthRoute{
	handler := NewMobileAuthHandler(db_pool)
	app.Post("/api/v1/mobile/auth/register", handler.Register)
	app.Post("api/v1/mobile/auth/login", handler.Login)
	return &MobileAuthRoute{}
}