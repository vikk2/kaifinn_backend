package follows

import (
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileFollowHandler struct {
	FollowService FollowService
}

func NewMobileFollowHandler(db_pool *sqlx.DB) *MobileFollowHandler {
	return &MobileFollowHandler{
		FollowService: NewFollowServiceImpl(db_pool),
	}
}

func (h *MobileFollowHandler) ToggleFollow(c fiber.Ctx) error {
	followerId := c.Locals("user_id").(int64)

	followingId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	follow, resp_err := h.FollowService.ToggleFollow(followerId, followingId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Follow_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("followed_success", constants.Follow_success, follow),
	)
}

func (h *MobileFollowHandler) ShowFollowers(c fiber.Ctx) error {
	viewerId := c.Locals("user_id").(int64)

	userId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	users, resp_err := h.FollowService.GetFollowers(userId, viewerId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Follow_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_followers_success", constants.Follow_success, fiber.Map{"followers": users}),
	)
}

func (h *MobileFollowHandler) ShowFollowing(c fiber.Ctx) error {
	viewerId := c.Locals("user_id").(int64)

	userId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	users, resp_err := h.FollowService.GetFollowing(userId, viewerId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Follow_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_following_success", constants.Follow_success, fiber.Map{"following": users}),
	)
}

// ShowStats គឺជាអ្វីដែលក្បាល profile ត្រូវការ៖ ចំនួន follower, following
// និងថាតើអ្នកកំពុងចូលកំពុងតាមដានគេឬទេ
func (h *MobileFollowHandler) ShowStats(c fiber.Ctx) error {
	viewerId := c.Locals("user_id").(int64)

	userId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	stats, resp_err := h.FollowService.GetStats(viewerId, userId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Follow_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_follow_stats_success", constants.Follow_success, stats),
	)
}
