package share

import (
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"kaifinn-api/pkg/utils"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileShareHandler struct {
	ShareService ShareService
}

func NewMobileShareHandler(db_pool *sqlx.DB) *MobileShareHandler {
	return &MobileShareHandler{
		ShareService: NewShareServiceImpl(db_pool),
	}
}


func (h *MobileShareHandler) RecordShare(c fiber.Ctx) error {
	var req CreateShareRequest
	v := utils.NewValidator()

	userId := c.Locals("user_id").(int64)

	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	// body ទទេគឺអនុញ្ញាត — channel មិន required ទេ
	if len(c.Body()) > 0 {
		if err := req.bind(c, v); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(
				response.NewResponseError("invalid_request", constants.Invalid_request, err),
			)
		}
	}

	share, resp_err := h.ShareService.RecordShare(userId, postId, req.Channel)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Share_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("share_post_success", constants.Share_success, share),
	)
}

// UnshareFromProfile ដក post ចេញពី tab Shares របស់អ្នកប្រើ
func (h *MobileShareHandler) UnshareFromProfile(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	share, resp_err := h.ShareService.UnshareFromProfile(userId, postId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Share_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("unshare_post_success", constants.Share_success, share),
	)
}

// ShowProfileShares គឺជាអ្វីដែល tab "Shares" លើ profile ត្រូវការ
//
// :id គឺជា profile ដែលកំពុងមើល រីឯ user_id ក្នុង token គឺជាអ្នកមើល —
// ទាំងពីរខុសគ្នានៅពេលមើល profile អ្នកដទៃ
func (h *MobileShareHandler) ShowProfileShares(c fiber.Ctx) error {
	viewerId := c.Locals("user_id").(int64)

	userId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	posts, resp_err := h.ShareService.GetProfileShares(userId, viewerId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Share_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_profile_shares_success", constants.Share_success, SharedPostListResponse{Posts: posts}),
	)
}
