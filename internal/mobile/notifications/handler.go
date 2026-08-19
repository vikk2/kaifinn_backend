package notifications

import (
	"strconv"

	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileNotificationHandler struct {
	NotificationService NotificationService
}

func NewMobileNotificationHandler(db_pool *sqlx.DB) *MobileNotificationHandler {
	return &MobileNotificationHandler{
		NotificationService: NewNotificationServiceImpl(db_pool),
	}
}

func (h *MobileNotificationHandler) GetNotifications(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	list, resp_err := h.NotificationService.List(userId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_notification_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_notifications_success", constants.Fetch_notification_success, list),
	)
}

func (h *MobileNotificationHandler) MarkRead(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)
	notificationId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	if resp_err := h.NotificationService.MarkRead(userId, notificationId); resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Read_notification_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("read_notification_success", constants.Read_notification_success, nil),
	)
}

func (h *MobileNotificationHandler) MarkAllRead(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	if resp_err := h.NotificationService.MarkAllRead(userId); resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Read_notification_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("read_notification_success", constants.Read_notification_success, nil),
	)
}

func (h *MobileNotificationHandler) Delete(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)
	notificationId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	if resp_err := h.NotificationService.Delete(userId, notificationId); resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Delete_notification_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("delete_notification_success", constants.Delete_notification_success, nil),
	)
}
