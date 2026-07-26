package auth

import (
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"kaifinn-api/pkg/utils"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebAuthHandler struct{
	Service AuthService
}

func NewWebAuthHandler(db_pool *sqlx.DB) *WebAuthHandler{
	return &WebAuthHandler{
		Service: NewAuthServiceImpl(db_pool),
	}
}

func (h *WebAuthHandler) Register(c fiber.Ctx) error{
	var req AuthRegisterRequest
	v := utils.NewValidator()

	if err := req.bind(c, v); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("request_invalid", constants.Invalid_request, err),
		)
	}

	result, resp_err := h.Service.Register(req)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("request_invalid", constants.Register_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusCreated).JSON(
		response.NewResponse("register_success", constants.Register_success, result),
	)
}

func (h *WebAuthHandler) Login(c fiber.Ctx) error{
	var req AuthLoginRequest
	v := utils.NewValidator()

	if err := req.bind(c, v); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("request_invalid", constants.Login_invalid, err),
		)
	}

	result, resp_err := h.Service.Login(req)

	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Login_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("login_success", constants.Login_success, result),
	)
}
