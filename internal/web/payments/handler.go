package payments

import (
	"strconv"

	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebPaymentHandler struct {
	PaymentService PaymentService
}

func NewWebPaymentHandler(db_pool *sqlx.DB) *WebPaymentHandler {
	return &WebPaymentHandler{
		PaymentService: NewPaymentServiceImpl(db_pool),
	}
}

// statusFor turns a failure into the HTTP code that describes it, so a caller
// can tell "you already own this" from "the gateway is down" without reading
// the message. Anything unmapped stays 400, which is what every handler in this
// codebase answered before there was anything else to say.
func statusFor(messageID string) int {
	switch messageID {
	case "course_not_found", "order_not_found":
		return fiber.StatusNotFound
	case "already_enrolled":
		return fiber.StatusConflict
	case "payment_required":
		return fiber.StatusPaymentRequired
	case "payments_unavailable":
		return fiber.StatusServiceUnavailable
	case "invalid_signature":
		return fiber.StatusBadRequest
	}
	return fiber.StatusBadRequest
}

// StartCheckout opens (or resumes) an order for a course.
func (h *WebPaymentHandler) StartCheckout(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	courseId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	checkout, resp_err := h.PaymentService.Checkout(userId, courseId)
	if resp_err != nil {
		return c.Status(statusFor(resp_err.MessageID)).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Checkout_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("checkout_started", constants.Checkout_success, checkout),
	)
}

// ShowOrder is polled by the checkout page while the QR is up.
func (h *WebPaymentHandler) ShowOrder(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	orderId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	order, resp_err := h.PaymentService.GetOrder(userId, orderId)
	if resp_err != nil {
		return c.Status(statusFor(resp_err.MessageID)).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_order_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_order_success", constants.Fetch_order_success, order),
	)
}

// CancelOrder is the buyer leaving the checkout without paying.
func (h *WebPaymentHandler) CancelOrder(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	orderId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	order, resp_err := h.PaymentService.CancelOrder(userId, orderId)
	if resp_err != nil {
		return c.Status(statusFor(resp_err.MessageID)).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_order_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("cancel_order_success", constants.Fetch_order_success, order),
	)
}

// Webhook receives CutLuy's payment events.
//
// Unauthenticated by necessity — CutLuy has no session — so the signature is
// the only thing standing between this endpoint and a stranger granting
// themselves a course. c.Body() is passed through untouched because the digest
// covers the exact bytes sent; binding to a struct and re-encoding would
// reorder keys and never match.
//
// Everything that is not a signature failure answers 200, including events for
// payments we cannot place. A non-2xx makes CutLuy retry, and retrying will not
// fix a payment that does not exist here.
func (h *WebPaymentHandler) Webhook(c fiber.Ctx) error {
	resp_err := h.PaymentService.HandleWebhook(c.Body(), c.Get("X-CutLuy-Signature"))
	if resp_err != nil {
		return c.Status(statusFor(resp_err.MessageID)).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Webhook_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("webhook_received", constants.Webhook_success, fiber.Map{"received": true}),
	)
}
