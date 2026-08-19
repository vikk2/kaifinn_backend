package payments

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"kaifinn-api/pkg/cutluy"
	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type PaymentService interface {
	Checkout(userID, courseID int64) (*CheckoutResponse, *responses.ErrorResponse)
	GetOrder(userID, orderID int64) (*OrderResponse, *responses.ErrorResponse)
	CancelOrder(userID, orderID int64) (*OrderResponse, *responses.ErrorResponse)
	HandleWebhook(rawBody []byte, signature string) *responses.ErrorResponse
}

type PaymentServiceImpl struct {
	PaymentRepo PaymentRepo
	Gateway     *cutluy.Client
}

func NewPaymentServiceImpl(db_pool *sqlx.DB) *PaymentServiceImpl {
	return &PaymentServiceImpl{
		PaymentRepo: NewPaymentRepoImpl(db_pool),
		Gateway:     cutluy.NewClient(),
	}
}

// Checkout is what a swipe on a course page reaches.
//
// Three ways out, in order:
//
//	already enrolled  → nothing to sell, say so
//	price is zero     → enrol on the spot, no gateway involved
//	otherwise         → an order with a KHQR to scan
//
// A buyer who swipes twice, reloads mid-payment, or comes back from another tab
// gets the SAME order back rather than a second charge — LiveOrder is checked
// before anything is created, and only an expired or finished one is replaced.
func (s *PaymentServiceImpl) Checkout(userID, courseID int64) (*CheckoutResponse, *responses.ErrorResponse) {
	course, resp_err := s.PaymentRepo.CourseForPurchase(courseID)
	if resp_err != nil {
		return nil, resp_err
	}

	enrolled, resp_err := s.PaymentRepo.IsEnrolled(userID, courseID)
	if resp_err != nil {
		return nil, resp_err
	}
	if enrolled {
		return nil, &responses.ErrorResponse{
			MessageID: "already_enrolled",
			Err:       fmt.Errorf("user %d is already enrolled on course %d", userID, courseID),
		}
	}

	// A free course has nothing to charge for, and sending someone to scan a
	// QR for $0.00 would be a gateway round trip to arrive back here anyway.
	if course.Price <= 0 {
		order, resp_err := s.PaymentRepo.CreateOrder(userID, courseID, 0)
		if resp_err != nil {
			return nil, resp_err
		}
		if resp_err := s.PaymentRepo.MarkPaidAndEnroll(order); resp_err != nil {
			return nil, resp_err
		}

		settled, resp_err := s.PaymentRepo.FindOrder(order.ID)
		if resp_err != nil {
			return nil, resp_err
		}
		return &CheckoutResponse{Order: settled, Enrolled: true}, nil
	}

	if existing, resp_err := s.PaymentRepo.LiveOrder(userID, courseID); resp_err != nil {
		return nil, resp_err
	} else if existing != nil && existing.QRString != nil {
		return &CheckoutResponse{Order: existing}, nil
	}

	order, resp_err := s.PaymentRepo.CreateOrder(userID, courseID, course.Price)
	if resp_err != nil {
		return nil, resp_err
	}

	payment, err := s.Gateway.CreatePayment(cutluy.CreateParams{
		Amount:      course.Price,
		ReferenceID: strconv.FormatInt(order.ID, 10),
		Metadata: map[string]any{
			"order_id":  order.ID,
			"course_id": courseID,
			"user_id":   userID,
		},
		// Keyed on the order, so a retry of THIS checkout is recognised while a
		// genuine second purchase attempt — which is a new order — is not.
		IdempotencyKey: fmt.Sprintf("order_%d", order.ID),
	})
	if err != nil {
		// The order stays behind as a pending row nobody can pay. It expires on
		// its own and the next swipe writes a fresh one; deleting it here would
		// erase the only evidence that the gateway was unreachable.
		_ = s.PaymentRepo.MarkStatus(order.ID, StatusFailed)

		if errors.Is(err, cutluy.ErrNotConfigured) {
			logs.NewCustomLog("PAYMENT_SVC_001", "checkout attempted with no CUTLUY_API_KEY configured", "error")
			return nil, &responses.ErrorResponse{MessageID: "payments_unavailable", Err: err}
		}

		logs.NewCustomLog("PAYMENT_SVC_002", fmt.Sprintf("gateway refused to open payment for order %d: %v", order.ID, err), "error")
		return nil, &responses.ErrorResponse{MessageID: "checkout_failed", Err: err}
	}

	if resp_err := s.PaymentRepo.AttachPayment(
		order.ID, payment.ID, payment.QRString, payment.CheckoutURL, payment.ExpiresAtTime(),
	); resp_err != nil {
		return nil, resp_err
	}

	fresh, resp_err := s.PaymentRepo.FindOrder(order.ID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &CheckoutResponse{Order: fresh}, nil
}

// GetOrder is what the checkout page polls while the QR is on screen.
//
// Webhooks are the primary path and this is the safety net: it asks the gateway
// directly whenever the order is still open, so a payment survives a webhook
// that was never delivered, arrived late, or was lost to a deploy.
func (s *PaymentServiceImpl) GetOrder(userID, orderID int64) (*OrderResponse, *responses.ErrorResponse) {
	order, resp_err := s.PaymentRepo.FindOrder(orderID)
	if resp_err != nil {
		return nil, resp_err
	}

	// Orders are addressed by a guessable integer, so ownership is checked
	// rather than assumed. Reported as not-found, not forbidden: whether
	// somebody else's order exists is not this caller's business.
	if order.UserID != userID {
		return nil, &responses.ErrorResponse{
			MessageID: "order_not_found",
			Err:       errors.New("order does not exist"),
		}
	}

	if !Terminal(order.Status) {
		if refreshed, resp_err := s.reconcile(order); resp_err == nil && refreshed != nil {
			order = refreshed
		}
	}

	enrolled, resp_err := s.PaymentRepo.IsEnrolled(userID, order.CourseID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &OrderResponse{Order: *order, Enrolled: enrolled}, nil
}

// CancelOrder is the buyer closing the checkout without paying. It only ever
// touches an order that has not been settled, so a cancel racing a payment
// leaves the payment standing.
func (s *PaymentServiceImpl) CancelOrder(userID, orderID int64) (*OrderResponse, *responses.ErrorResponse) {
	order, resp_err := s.PaymentRepo.FindOrder(orderID)
	if resp_err != nil {
		return nil, resp_err
	}

	if order.UserID != userID {
		return nil, &responses.ErrorResponse{
			MessageID: "order_not_found",
			Err:       errors.New("order does not exist"),
		}
	}

	if !Terminal(order.Status) {
		if resp_err := s.PaymentRepo.MarkStatus(order.ID, StatusCanceled); resp_err != nil {
			return nil, resp_err
		}
	}

	return s.GetOrder(userID, orderID)
}

// HandleWebhook is CutLuy telling us what happened.
//
// Nothing here trusts the body until VerifyWebhook has passed: the endpoint is
// public, and an unsigned POST claiming payment.completed would otherwise be a
// free course for anyone who found the URL.
func (s *PaymentServiceImpl) HandleWebhook(rawBody []byte, signature string) *responses.ErrorResponse {
	event, err := s.Gateway.VerifyWebhook(rawBody, signature)
	if err != nil {
		logs.NewCustomLog("PAYMENT_SVC_003", fmt.Sprintf("rejected a webhook: %v", err), "warn")
		return &responses.ErrorResponse{MessageID: "invalid_signature", Err: err}
	}

	payment := event.Data.Payment

	order, resp_err := s.PaymentRepo.FindOrderByPaymentID(payment.ID)
	if resp_err != nil {
		// An event for a payment we have no record of. Logged and accepted:
		// answering non-2xx would have CutLuy retry something that can never
		// succeed, and the retries would outlive the mistake that caused it.
		logs.NewCustomLog("PAYMENT_SVC_004", fmt.Sprintf("webhook %s referenced unknown payment %s", event.ID, payment.ID), "warn")
		return nil
	}

	// Claim the delivery before acting on it. A redelivery stops here.
	fresh, resp_err := s.PaymentRepo.RecordEvent(event.ID, event.Type, &order.ID)
	if resp_err != nil {
		return resp_err
	}
	if !fresh {
		return nil
	}

	return s.apply(order, &payment)
}

// apply moves an order to match what the gateway says the payment is doing.
// Shared by the webhook and the polling path so both settle a payment the same
// way, and so neither can grow its own idea of what "paid" means.
func (s *PaymentServiceImpl) apply(order *Order, payment *cutluy.Payment) *responses.ErrorResponse {
	switch payment.Status {
	case cutluy.StatusPaid:
		// The one check that cannot be skipped: honour the amount that was
		// actually collected, not the one we asked for. A payment for less than
		// the price is refused access and flagged rather than quietly accepted.
		paid, err := payment.AmountFloat()
		if err != nil {
			logs.NewCustomLog("PAYMENT_SVC_005", fmt.Sprintf("payment %s reported an unparseable amount %q", payment.ID, payment.Amount), "error")
			return &responses.ErrorResponse{MessageID: "settle_order_failed", Err: err}
		}

		// Half a cent of slack, so a gateway that rounds its own decimal does
		// not strand a correct payment.
		if paid+0.005 < order.Amount || math.IsNaN(paid) {
			logs.NewCustomLog("PAYMENT_SVC_006", fmt.Sprintf("order %d expected %.2f but payment %s collected %.2f — not granting access", order.ID, order.Amount, payment.ID, paid), "error")
			return &responses.ErrorResponse{
				MessageID: "amount_mismatch",
				Err:       fmt.Errorf("collected %.2f for an order of %.2f", paid, order.Amount),
			}
		}

		return s.PaymentRepo.MarkPaidAndEnroll(order)

	case cutluy.StatusScanned:
		return s.PaymentRepo.MarkStatus(order.ID, StatusScanned)

	case cutluy.StatusExpired:
		return s.PaymentRepo.MarkStatus(order.ID, StatusExpired)

	case cutluy.StatusFailed:
		return s.PaymentRepo.MarkStatus(order.ID, StatusFailed)
	}

	return nil
}

// reconcile asks the gateway what an open order's payment is really doing and
// applies the answer. A gateway that cannot be reached is not an error the
// poller needs to see — the QR is still on screen and the next poll tries
// again — so the caller keeps the order it already had.
func (s *PaymentServiceImpl) reconcile(order *Order) (*Order, *responses.ErrorResponse) {
	if order.ProviderPaymentID == nil {
		return order, nil
	}

	payment, err := s.Gateway.GetPayment(*order.ProviderPaymentID)
	if err != nil {
		logs.NewCustomLog("PAYMENT_SVC_007", fmt.Sprintf("could not re-read payment %s for order %d: %v", *order.ProviderPaymentID, order.ID, err), "warn")
		return order, nil
	}

	if resp_err := s.apply(order, payment); resp_err != nil {
		return order, resp_err
	}

	return s.PaymentRepo.FindOrder(order.ID)
}
