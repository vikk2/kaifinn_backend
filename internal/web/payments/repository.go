package payments

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type PaymentRepo interface {
	CourseForPurchase(courseID int64) (*PurchasableCourse, *responses.ErrorResponse)
	LiveOrder(userID, courseID int64) (*Order, *responses.ErrorResponse)
	CreateOrder(userID, courseID int64, amount float64) (*Order, *responses.ErrorResponse)
	AttachPayment(orderID int64, paymentID, qrString, checkoutURL string, expiresAt time.Time) *responses.ErrorResponse
	FindOrder(orderID int64) (*Order, *responses.ErrorResponse)
	FindOrderByPaymentID(paymentID string) (*Order, *responses.ErrorResponse)
	MarkStatus(orderID int64, status string) *responses.ErrorResponse
	MarkPaidAndEnroll(order *Order) *responses.ErrorResponse
	IsEnrolled(userID, courseID int64) (bool, *responses.ErrorResponse)
	RecordEvent(eventID, eventType string, orderID *int64) (bool, *responses.ErrorResponse)
}

// PurchasableCourse is the little the checkout needs to know about a course:
// what it costs, and whether it still exists.
type PurchasableCourse struct {
	ID    int64   `db:"id"`
	Title string  `db:"title"`
	Price float64 `db:"price"`
}

type PaymentRepoImpl struct {
	db_pool *sqlx.DB
}

func NewPaymentRepoImpl(db_pool *sqlx.DB) *PaymentRepoImpl {
	return &PaymentRepoImpl{db_pool: db_pool}
}

// The column list every order read shares. Selected explicitly rather than with
// `o.*` so adding an audit column to the table does not silently widen what the
// API returns.
const orderColumns = `o.id, o.user_id, o.course_id, o.amount, o.currency, o.status,
	o.provider, o.provider_payment_id, o.qr_string, o.checkout_url,
	o.expires_at, o.paid_at, o.created_at,
	c.title AS course_title, c.thumbnail_url AS course_thumbnail_url`

func (r *PaymentRepoImpl) CourseForPurchase(courseID int64) (*PurchasableCourse, *responses.ErrorResponse) {
	var course PurchasableCourse

	query := `SELECT id, title, COALESCE(price, 0) AS price
		FROM tbl_courses WHERE id = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&course, query, courseID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &responses.ErrorResponse{
				MessageID: "course_not_found",
				Err:       fmt.Errorf("course %d does not exist", courseID),
			}
		}
		logs.NewCustomLog("PAYMENT_DB_001", fmt.Sprintf("failed to load course %d for purchase: %v", courseID, err), "error")
		return nil, &responses.ErrorResponse{MessageID: "checkout_failed", Err: err}
	}

	return &course, nil
}

// LiveOrder is this buyer's open attempt at this course, if there is one.
//
// "Open" means pending or scanned AND not past its deadline — a QR that has
// timed out is dead even while the gateway still calls it pending, and handing
// it back would show a code no bank app will honour. Newest first: an order
// that somehow overlapped an older one is the one the buyer is looking at.
func (r *PaymentRepoImpl) LiveOrder(userID, courseID int64) (*Order, *responses.ErrorResponse) {
	var order Order

	query := `SELECT ` + orderColumns + `
		FROM tbl_course_orders o
		JOIN tbl_courses c ON c.id = o.course_id
		WHERE o.user_id = $1 AND o.course_id = $2
			AND o.status IN ('pending', 'scanned')
			AND (o.expires_at IS NULL OR o.expires_at > NOW())
			AND o.deleted_at IS NULL
		ORDER BY o.created_at DESC
		LIMIT 1`

	if err := r.db_pool.Get(&order, query, userID, courseID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		logs.NewCustomLog("PAYMENT_DB_002", fmt.Sprintf("failed to look up live order for user %d on course %d: %v", userID, courseID, err), "error")
		return nil, &responses.ErrorResponse{MessageID: "checkout_failed", Err: err}
	}

	return &order, nil
}

// CreateOrder writes the intent before any money is asked for, so a payment
// that succeeds while our answer is lost in flight still has a row to land on.
func (r *PaymentRepoImpl) CreateOrder(userID, courseID int64, amount float64) (*Order, *responses.ErrorResponse) {
	var id int64

	insert := `INSERT INTO tbl_course_orders (user_id, course_id, amount, status, created_by)
		VALUES ($1, $2, $3, $4, $1) RETURNING id`

	if err := r.db_pool.Get(&id, insert, userID, courseID, amount, StatusPending); err != nil {
		logs.NewCustomLog("PAYMENT_DB_003", fmt.Sprintf("failed to create order for user %d on course %d: %v", userID, courseID, err), "error")
		return nil, &responses.ErrorResponse{MessageID: "checkout_failed", Err: err}
	}

	return r.FindOrder(id)
}

// AttachPayment records what the gateway gave back for an order we had already
// written.
func (r *PaymentRepoImpl) AttachPayment(orderID int64, paymentID, qrString, checkoutURL string, expiresAt time.Time) *responses.ErrorResponse {
	update := `UPDATE tbl_course_orders
		SET provider_payment_id = $2, qr_string = $3, checkout_url = $4,
			expires_at = $5, updated_at = NOW()
		WHERE id = $1`

	var deadline any
	if !expiresAt.IsZero() {
		deadline = expiresAt
	}

	if _, err := r.db_pool.Exec(update, orderID, paymentID, qrString, checkoutURL, deadline); err != nil {
		logs.NewCustomLog("PAYMENT_DB_004", fmt.Sprintf("failed to attach payment %s to order %d: %v", paymentID, orderID, err), "error")
		return &responses.ErrorResponse{MessageID: "checkout_failed", Err: err}
	}

	return nil
}

func (r *PaymentRepoImpl) FindOrder(orderID int64) (*Order, *responses.ErrorResponse) {
	return r.getOrder(`WHERE o.id = $1 AND o.deleted_at IS NULL`, orderID, "PAYMENT_DB_005")
}

func (r *PaymentRepoImpl) FindOrderByPaymentID(paymentID string) (*Order, *responses.ErrorResponse) {
	return r.getOrder(`WHERE o.provider_payment_id = $1 AND o.deleted_at IS NULL`, paymentID, "PAYMENT_DB_006")
}

func (r *PaymentRepoImpl) getOrder(where string, arg any, logCode string) (*Order, *responses.ErrorResponse) {
	var order Order

	query := `SELECT ` + orderColumns + `
		FROM tbl_course_orders o
		JOIN tbl_courses c ON c.id = o.course_id ` + where

	if err := r.db_pool.Get(&order, query, arg); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &responses.ErrorResponse{
				MessageID: "order_not_found",
				Err:       errors.New("order does not exist"),
			}
		}
		logs.NewCustomLog(logCode, fmt.Sprintf("failed to load order (%v): %v", arg, err), "error")
		return nil, &responses.ErrorResponse{MessageID: "fetch_order_failed", Err: err}
	}

	return &order, nil
}

// MarkStatus moves an order that did not end in money — scanned, expired,
// failed, canceled.
//
// The WHERE clause refuses to move an order that has already finished: a late
// `payment.expired` arriving behind a `payment.completed` is a delivery order
// we do not control, and it must not take away access that was granted.
func (r *PaymentRepoImpl) MarkStatus(orderID int64, status string) *responses.ErrorResponse {
	update := `UPDATE tbl_course_orders
		SET status = $2, updated_at = NOW()
		WHERE id = $1 AND status IN ('pending', 'scanned')`

	if _, err := r.db_pool.Exec(update, orderID, status); err != nil {
		logs.NewCustomLog("PAYMENT_DB_007", fmt.Sprintf("failed to mark order %d as %s: %v", orderID, status, err), "error")
		return &responses.ErrorResponse{MessageID: "update_order_failed", Err: err}
	}

	return nil
}

// MarkPaidAndEnroll is the moment the purchase becomes access, and the only
// place enrolment is granted by payment.
//
// One transaction: marking the order paid and enrolling the buyer are the same
// fact, and a crash between them would leave money taken with nothing to watch.
// The status guard doubles as the concurrency guard — a webhook and a poll
// racing to honour the same payment both run this, and whichever loses updates
// zero rows and stops, so enrollment_count is bumped exactly once.
func (r *PaymentRepoImpl) MarkPaidAndEnroll(order *Order) *responses.ErrorResponse {
	tx, err := r.db_pool.Beginx()
	if err != nil {
		logs.NewCustomLog("PAYMENT_DB_008", fmt.Sprintf("failed to open tx to settle order %d: %v", order.ID, err), "error")
		return &responses.ErrorResponse{MessageID: "settle_order_failed", Err: err}
	}
	defer tx.Rollback()

	settle := `UPDATE tbl_course_orders
		SET status = $2, paid_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND status IN ('pending', 'scanned')`

	result, err := tx.Exec(settle, order.ID, StatusPaid)
	if err != nil {
		logs.NewCustomLog("PAYMENT_DB_009", fmt.Sprintf("failed to settle order %d: %v", order.ID, err), "error")
		return &responses.ErrorResponse{MessageID: "settle_order_failed", Err: err}
	}

	// Already settled by whoever got here first — their transaction did the
	// enrolment too, so there is nothing left to do and nothing to report.
	if moved, err := result.RowsAffected(); err == nil && moved == 0 {
		return nil
	}

	// Same insert tbl_course_enrollments has always taken, including the
	// re-enrol path: someone who left a course they bought and comes back is
	// the same enrolment restored, not a second one.
	enroll := `INSERT INTO tbl_course_enrollments (user_id, course_id, created_by)
		VALUES ($1, $2, $1)
		ON CONFLICT (user_id, course_id)
		DO UPDATE SET deleted_at = NULL, deleted_by = NULL,
			created_at = NOW(), created_by = $1`

	if _, err := tx.Exec(enroll, order.UserID, order.CourseID); err != nil {
		logs.NewCustomLog("PAYMENT_DB_010", fmt.Sprintf("failed to enroll user %d after paying for course %d: %v", order.UserID, order.CourseID, err), "error")
		return &responses.ErrorResponse{MessageID: "settle_order_failed", Err: err}
	}

	bump := `UPDATE tbl_courses SET enrollment_count = COALESCE(enrollment_count, 0) + 1
		WHERE id = $1`

	if _, err := tx.Exec(bump, order.CourseID); err != nil {
		logs.NewCustomLog("PAYMENT_DB_011", fmt.Sprintf("failed to bump enrollment count for course %d: %v", order.CourseID, err), "error")
		return &responses.ErrorResponse{MessageID: "settle_order_failed", Err: err}
	}

	if err := tx.Commit(); err != nil {
		logs.NewCustomLog("PAYMENT_DB_012", fmt.Sprintf("failed to commit settlement of order %d: %v", order.ID, err), "error")
		return &responses.ErrorResponse{MessageID: "settle_order_failed", Err: err}
	}

	return nil
}

func (r *PaymentRepoImpl) IsEnrolled(userID, courseID int64) (bool, *responses.ErrorResponse) {
	var one int

	query := `SELECT 1 FROM tbl_course_enrollments
		WHERE user_id = $1 AND course_id = $2 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&one, query, userID, courseID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		logs.NewCustomLog("PAYMENT_DB_013", fmt.Sprintf("failed to check enrollment for user %d on course %d: %v", userID, courseID, err), "error")
		return false, &responses.ErrorResponse{MessageID: "check_enrollment_failed", Err: err}
	}

	return true, nil
}

// RecordEvent claims a webhook delivery, reporting whether this call is the one
// that got it. False means the event was handled already and the caller should
// answer 200 without doing anything: CutLuy retries until it sees a 2xx, so a
// redelivery is expected traffic rather than an error.
func (r *PaymentRepoImpl) RecordEvent(eventID, eventType string, orderID *int64) (bool, *responses.ErrorResponse) {
	insert := `INSERT INTO tbl_payment_events (event_id, order_id, type)
		VALUES ($1, $2, $3) ON CONFLICT (event_id) DO NOTHING`

	result, err := r.db_pool.Exec(insert, eventID, orderID, eventType)
	if err != nil {
		logs.NewCustomLog("PAYMENT_DB_014", fmt.Sprintf("failed to record webhook event %s: %v", eventID, err), "error")
		return false, &responses.ErrorResponse{MessageID: "webhook_failed", Err: err}
	}

	inserted, err := result.RowsAffected()
	if err != nil {
		// The driver could not say. Treating it as fresh risks handling twice,
		// which MarkPaidAndEnroll is already built to absorb; treating it as a
		// duplicate would drop a payment on the floor.
		return true, nil
	}

	return inserted > 0, nil
}
