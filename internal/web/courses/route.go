package courses

import (
	"kaifinn-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebCourseRoute struct{
	Handler *WebCourseHandler
}

func NewWebCourseRoute(app *fiber.App, db_pool *sqlx.DB) *WebCourseRoute{
	handler := NewWebCourseHandler(db_pool)

	v1 := app.Group("/api/v1/web", middleware.NewMiddleWare())
	courses := v1.Group("/courses")

	courses.Get("/", handler.ShowFeed)
	courses.Get("/:id", handler.ShowCourseDetail)

	return &WebCourseRoute{
		Handler: handler,
	}
}