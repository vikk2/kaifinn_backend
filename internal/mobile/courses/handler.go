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
	viewerId := c.Locals("user_id").(int64)
	category := c.Query("category", "")

	courses, resp_err := h.CourseService.CourseFeed(category, viewerId)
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

	courses, resp_err := h.CourseService.ShowCourseDetail(courseId, c.Locals("user_id").(int64))
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_course_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_course_success", constants.Fetch_course_success, courses),
	)
}

// ToggleSave រក្សាទុក course សម្រាប់ពេលក្រោយ ឬដកវាចេញ
func (h *MobileCourseHandler) ToggleSave(c fiber.Ctx) error{
	userId := c.Locals("user_id").(int64)

	courseId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	saved, resp_err := h.CourseService.ToggleSave(userId, courseId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_course_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("save_course_success", constants.Fetch_course_success, saved),
	)
}

// ShowSaved គឺជា course ដែល profile មួយបានរក្សាទុក
func (h *MobileCourseHandler) ShowSaved(c fiber.Ctx) error{
	viewerId := c.Locals("user_id").(int64)

	userId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	courses, resp_err := h.CourseService.SavedCourses(userId, viewerId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_course_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_saved_courses_success", constants.Fetch_course_success, courses),
	)
}

// ToggleEnroll ចុះឈ្មោះ course ឬដកខ្លួនចេញ
func (h *MobileCourseHandler) ToggleEnroll(c fiber.Ctx) error{
	userId := c.Locals("user_id").(int64)

	courseId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	enrolled, resp_err := h.CourseService.ToggleEnrollment(userId, courseId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_course_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("enroll_course_success", constants.Fetch_course_success, enrolled),
	)
}

// ShowEnrolled គឺជា course ដែល profile មួយបានចុះឈ្មោះ
func (h *MobileCourseHandler) ShowEnrolled(c fiber.Ctx) error{
	viewerId := c.Locals("user_id").(int64)

	userId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	courses, resp_err := h.CourseService.EnrolledCourses(userId, viewerId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_course_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_enrolled_courses_success", constants.Fetch_course_success, courses),
	)
}
