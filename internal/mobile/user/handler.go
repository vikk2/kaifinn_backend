package user

import (
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"kaifinn-api/pkg/utils"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileUserHandler struct{
	UserService UserService
}

func NewMobileUserHandler(db_pool *sqlx.DB) *MobileUserHandler{
	return &MobileUserHandler{
		UserService: NewUserServiceImpl(db_pool),
	}
}

func (h *MobileUserHandler) ShowProfile(c fiber.Ctx) error {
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

func (h *MobileUserHandler) UpdateProfile(c fiber.Ctx) error{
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

func (h *MobileUserHandler) ShowPublicProfile(c fiber.Ctx) error {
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