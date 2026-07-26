package courses

import (
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileCourseHandler struct{
	CourseService CourseService
}

func NewMobileCourseHandler(db_pool *sqlx.DB) *MobileCourseHandler{
	return &MobileCourseHandler{
		CourseService: NewCourseServiceImpl(db_pool),
	}
}

func (h *MobileCourseHandler) ShowFeed(c fiber.Ctx) error{
	category := c.Query("category", "")

	courses, resp_err := h.CourseService.CourseFeed(category)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_course_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_courses_success", constants.Fetch_course_success, courses),
	)
}

func (h *MobileCourseHandler) ShowCourseDetail(c fiber.Ctx) error{
	courseId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	courses, resp_err := h.CourseService.ShowCourseDetail(courseId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_course_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_course_success", constants.Fetch_course_success, courses),
	)
}