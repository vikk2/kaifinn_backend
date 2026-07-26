package courses

import (
	"kaifinn-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileCourseRoute struct{
	Handler *MobileCourseHandler
}

func NewMobileCourseRoute(app *fiber.App, db_pool *sqlx.DB) *MobileCourseRoute{
	handler := NewMobileCourseHandler(db_pool)

	v1 := app.Group("/api/v1/mobile", middleware.NewMiddleWare())
	courses := v1.Group("/courses")

	courses.Get("/", handler.ShowFeed)
	courses.Get("/:id", handler.ShowCourseDetail)

	return &MobileCourseRoute{
		Handler: handler,
	}
}