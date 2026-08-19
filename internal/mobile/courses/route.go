package courses

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileCourseRoute struct{
	Handler *MobileCourseHandler
}

func NewMobileCourseRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *MobileCourseRoute{
	handler := NewMobileCourseHandler(db_pool)

	v1 := app.Group("/api/v1/mobile", mw)
	courses := v1.Group("/courses")

	courses.Get("/", handler.ShowFeed)
	courses.Get("/:id", handler.ShowCourseDetail)
	courses.Post("/:id/save", handler.ToggleSave)
	courses.Post("/:id/enroll", handler.ToggleEnroll)

	v1.Get("/users/:id/courses", handler.ShowSaved)
	v1.Get("/users/:id/enrollments", handler.ShowEnrolled)

	return &MobileCourseRoute{
		Handler: handler,
	}
}