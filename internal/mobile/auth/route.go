package auth

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
)

type MobileAuthRoute struct{

}

// mw គឺជា middleware ដែលពិនិត្យ session — logout ត្រូវការវា ព្រោះវាដក
// session របស់អ្នកហៅចេញ, ដូច្នេះយើងត្រូវដឹងច្បាស់ថាអ្នកហៅជានរណា.
// register និង login នៅខាងក្រៅវា៖ អ្នកមិនទាន់មាន session នៅឡើយ.
func NewMobileAuthRoute(app *fiber.App, db_pool *sqlx.DB, rdb *redis.Client, mw fiber.Handler) *MobileAuthRoute{
	handler := NewMobileAuthHandler(db_pool, rdb)
	app.Post("/api/v1/mobile/auth/register", handler.Register)
	app.Post("/api/v1/mobile/auth/login", handler.Login)
	app.Post("/api/v1/mobile/auth/logout", mw, handler.Logout)
	return &MobileAuthRoute{}
}
