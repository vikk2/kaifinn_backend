package payments

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebPaymentRoute struct {
	Handler *WebPaymentHandler
}

func NewWebPaymentRoute(app *fiber.App, db_pool *sqlx.DB, mw fiber.Handler) *WebPaymentRoute {
	handler := NewWebPaymentHandler(db_pool)

	v1 := app.Group("/api/v1/web", mw)

	// Buying is an act by a signed-in person, so checkout hangs off the course
	// it is buying and sits behind the session middleware with everything else.
	v1.Post("/courses/:id/checkout", handler.StartCheckout)
	v1.Get("/orders/:id", handler.ShowOrder)
	v1.Post("/orders/:id/cancel", handler.CancelOrder)

	// Registered on `app` rather than on the `v1` group above, deliberately:
	// CutLuy posts here with no session and no bearer token, and putting it
	// inside the group would have the middleware reject every payment event as
	// unauthenticated. Its signature check is what takes the middleware's place
	// — see PaymentServiceImpl.HandleWebhook.
	app.Post("/api/v1/web/payments/cutluy/webhook", handler.Webhook)

	return &WebPaymentRoute{
		Handler: handler,
	}
}
