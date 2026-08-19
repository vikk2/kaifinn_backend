package likes

import (
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileLikeHandler struct{
	LikeService LikeService
}

func NewMobileLikeHandler(db_pool *sqlx.DB) *MobileLikeHandler{
	return &MobileLikeHandler{
		LikeService: NewLikeServiceImpl(db_pool),
	}
}

func (h *MobileLikeHandler) ToggleLike(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	like, resp_err := h.LikeService.ToggleLike(userId, postId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Like_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("liked_success", constants.Like_success, like),
	)
}

func (h *MobileLikeHandler) ShowLikers(c fiber.Ctx) error {
	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	likers, resp_err := h.LikeService.GetLikers(postId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Like_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_likers_success", constants.Like_success, fiber.Map{"likers": likers}),
	)
}
