package user

import (
	"strings"
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"kaifinn-api/pkg/utils"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebUserHandler struct{
	UserService UserService
}

func NewWebUserHandler(db_pool *sqlx.DB) *WebUserHandler{
	return &WebUserHandler{
		UserService: NewUserServiceImpl(db_pool),
	}
}

func (h *WebUserHandler) Suggestions(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	// default 10, override with ?limit= (clamped so a huge value can't dump the table)
	limit := 10
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if limit > 50 {
		limit = 50
	}

	users, resp_err := h.UserService.GetSuggestions(userId, limit)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.ShowProfile_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_suggestions_success", constants.ShowProfile_success, users),
	)
}

func (h *WebUserHandler) ShowProfile(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64) // យក user id សម្រាប់ authorize 

	user_pf, err := h.UserService.GetProfile(userId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("show_profile_failed", constants.ShowProfile_failed, err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_profile_success", constants.ShowProfile_success, user_pf),
	)
}

func (h *WebUserHandler) UpdateProfile(c fiber.Ctx) error{
	userId := c.Locals("user_id").(int64) // យក user id សម្រាប់ authorize 

	var user UpdateProfileRequest
	v := utils.NewValidator()

	if err := user.bind(c, v); err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, err),
		)
	}

	user_pf, resp_err := h.UserService.UpdateProfile(userId, user)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("update_profile_failed", constants.Update_profile_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("update_profile_success", constants.Update_profile_success, user_pf),
	)
}

func (h *WebUserHandler) ShowPublicProfile(c fiber.Ctx) error {
	userId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponse("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	user_pf, resp_err := h.UserService.GetPublicProfile(userId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.ShowProfile_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_profile_success", constants.ShowProfile_success, user_pf),
	)
}

func (h *WebUserHandler) ShowProfileByUsername(c fiber.Ctx) error {
	username := c.Params("username")
	if username == "" {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, nil),
		)
	}

	user_pf, resp_err := h.UserService.GetPublicProfileByUsername(username)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.ShowProfile_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_profile_success", constants.ShowProfile_success, user_pf),
	)
}

// GET /users/search?q=...&limit=
//
// An empty q returns nothing rather than everyone: a picker that lists the
// whole userbase before a letter is typed is not a picker.
func (h *WebUserHandler) Search(c fiber.Ctx) error {
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		return c.Status(fiber.StatusOK).JSON(
			response.NewResponse("show_profile_success", constants.ShowProfile_success, UserListResponse{Users: []UserPublicProfile{}}),
		)
	}

	limit := 8
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 25 {
			limit = parsed
		}
	}

	users, resp_err := h.UserService.SearchUsers(query, limit)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.ShowProfile_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_profile_success", constants.ShowProfile_success, users),
	)
}
