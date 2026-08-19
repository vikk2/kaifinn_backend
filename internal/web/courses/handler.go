package courses

import (
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebCourseHandler struct{
	CourseService CourseService
}

func NewWebCourseHandler(db_pool *sqlx.DB) *WebCourseHandler{
	return &WebCourseHandler{
		CourseService: NewCourseServiceImpl(db_pool),
	}
}

func (h *WebCourseHandler) ShowFeed(c fiber.Ctx) error{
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

func (h *WebCourseHandler) ShowCourseDetail(c fiber.Ctx) error{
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
func (h *WebCourseHandler) ToggleSave(c fiber.Ctx) error{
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
func (h *WebCourseHandler) ShowSaved(c fiber.Ctx) error{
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
func (h *WebCourseHandler) ToggleEnroll(c fiber.Ctx) error{
	userId := c.Locals("user_id").(int64)

	courseId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	enrolled, resp_err := h.CourseService.ToggleEnrollment(userId, courseId)
	if resp_err != nil {
		// A paid course nobody has paid for is not a bad request — it is a
		// request that needs money first, and 402 is what tells the page to
		// open the checkout rather than show an error.
		if resp_err.MessageID == "payment_required" {
			return c.Status(fiber.StatusPaymentRequired).JSON(
				response.NewResponseError(resp_err.MessageID, constants.Payment_required, resp_err.Err),
			)
		}

		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_course_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("enroll_course_success", constants.Fetch_course_success, enrolled),
	)
}

// ShowEnrolled គឺជា course ដែល profile មួយបានចុះឈ្មោះ
func (h *WebCourseHandler) ShowEnrolled(c fiber.Ctx) error{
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

// A course's lessons. Locked ones are included — the list is how a course sells
// itself — but without their video_url; see ListLessons.
func (h *WebCourseHandler) ShowLessons(c fiber.Ctx) error{
	courseId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	lessons, resp_err := h.CourseService.ListLessons(courseId, c.Locals("user_id").(int64))
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_course_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_lessons_success", constants.Fetch_course_success, lessons),
	)
}

// One lesson, for the player.
//
// 403 rather than 400 when it is locked: the request was well formed and the
// lesson exists, the viewer simply has not bought it — and the page needs to
// tell those apart to say "enrol to watch this" instead of "something broke".
func (h *WebCourseHandler) ShowLesson(c fiber.Ctx) error{
	courseId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	lessonId, lesson_err := strconv.ParseInt(c.Params("lessonId"), 10, 64)
	if lesson_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, lesson_err),
		)
	}

	lesson, resp_err := h.CourseService.GetLesson(courseId, lessonId, c.Locals("user_id").(int64))
	if resp_err != nil {
		status := fiber.StatusBadRequest
		if resp_err.MessageID == "lesson_locked" {
			status = fiber.StatusForbidden
		}
		if resp_err.MessageID == "lesson_not_found" {
			status = fiber.StatusNotFound
		}

		return c.Status(status).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_course_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_lesson_success", constants.Fetch_course_success, lesson),
	)
}

// Marks a lesson finished, or unmarks it.
//
// 403 when the lesson is locked, matching ShowLesson: marking something you have
// not bought is the same refusal as watching it, and the page should not have to
// tell two failures apart.
func (h *WebCourseHandler) ToggleLessonComplete(c fiber.Ctx) error{
	courseId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	lessonId, lesson_err := strconv.ParseInt(c.Params("lessonId"), 10, 64)
	if lesson_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, lesson_err),
		)
	}

	progress, resp_err := h.CourseService.ToggleLessonComplete(courseId, lessonId, c.Locals("user_id").(int64))
	if resp_err != nil {
		status := fiber.StatusBadRequest
		if resp_err.MessageID == "lesson_locked" {
			status = fiber.StatusForbidden
		}
		if resp_err.MessageID == "lesson_not_found" {
			status = fiber.StatusNotFound
		}

		return c.Status(status).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_course_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("lesson_progress_success", constants.Fetch_course_success, progress),
	)
}
