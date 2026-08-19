package links

import (
	"fmt"

	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/unfurl"

	"github.com/gofiber/fiber/v3"
)

type LinkHandler struct{}

func NewLinkHandler() *LinkHandler {
	return &LinkHandler{}
}


func (h *LinkHandler) GetPreview(c fiber.Ctx) error {
	raw := c.Query("url")
	if raw == "" {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("url_required", constants.Invalid_request, nil),
		)
	}

	preview, err := unfurl.Fetch(raw)
	if err != nil {
		logs.NewCustomLog("LINK_001", fmt.Sprintf("could not unfurl %q: %v", raw, err), "info")
		return c.Status(fiber.StatusUnprocessableEntity).JSON(
			response.NewResponseError("link_preview_failed", constants.Fetch_link_preview_failed, err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("link_preview_success", constants.Fetch_link_preview_success, fiber.Map{
			"link": preview,
		}),
	)
}
