package courses

import (

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebCourseRoute struct{
	Handler *WebCourseHandler
}

func NewWebCourseRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *WebCourseRoute{
	handler := NewWebCourseHandler(db_pool)

	v1 := app.Group("/api/v1/web", mw)
	courses := v1.Group("/courses")

	courses.Get("/", handler.ShowFeed)
	courses.Get("/:id", handler.ShowCourseDetail)
	courses.Get("/:id/lessons", handler.ShowLessons)
	courses.Get("/:id/lessons/:lessonId", handler.ShowLesson)
	courses.Post("/:id/lessons/:lessonId/complete", handler.ToggleLessonComplete)
	courses.Post("/:id/save", handler.ToggleSave)
	courses.Post("/:id/enroll", handler.ToggleEnroll)

	v1.Get("/users/:id/courses", handler.ShowSaved)
	v1.Get("/users/:id/enrollments", handler.ShowEnrolled)

	return &WebCourseRoute{
		Handler: handler,
	}
}