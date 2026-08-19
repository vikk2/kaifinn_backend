package payments

import "time"

// Order statuses. The first five are CutLuy's own, kept spelled the same so a
// status coming off the wire is stored rather than translated; `canceled` is
// ours, for an order abandoned before the gateway had an opinion.
const (
	StatusPending  = "pending"
	StatusScanned  = "scanned"
	StatusPaid     = "paid"
	StatusExpired  = "expired"
	StatusFailed   = "failed"
	StatusCanceled = "canceled"
)

// Terminal reports whether a status can still change. Paid, expired, failed and
// canceled are the end of an order — polling one is pointless, and a webhook
// arriving to move a paid order elsewhere is refused rather than obeyed.
func Terminal(status string) bool {
	switch status {
	case StatusPaid, StatusExpired, StatusFailed, StatusCanceled:
		return true
	}
	return false
}

// Order is one attempt to buy one course.
//
// `Amount` is the price at the moment of checkout, copied rather than joined:
// repricing a course must not rewrite what somebody already paid.
type Order struct {
	ID       int64   `db:"id" json:"id"`
	UserID   int64   `db:"user_id" json:"user_id"`
	CourseID int64   `db:"course_id" json:"course_id"`
	Amount   float64 `db:"amount" json:"amount"`
	Currency string  `db:"currency" json:"currency"`
	Status   string  `db:"status" json:"status"`

	Provider          string  `db:"provider" json:"provider"`
	ProviderPaymentID *string `db:"provider_payment_id" json:"-"`

	// What the checkout page renders: the KHQR payload itself, and the
	// gateway's hosted page for anyone whose camera and screen are the same
	// device.
	QRString    *string `db:"qr_string" json:"qr_string"`
	CheckoutURL *string `db:"checkout_url" json:"checkout_url"`

	ExpiresAt *time.Time `db:"expires_at" json:"expires_at"`
	PaidAt    *time.Time `db:"paid_at" json:"paid_at"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`

	// Joined for the checkout page, which otherwise needs a second request just
	// to name what is being bought.
	CourseTitle     string  `db:"course_title" json:"course_title"`
	CourseThumbnail *string `db:"course_thumbnail_url" json:"course_thumbnail_url"`
}

// CheckoutResponse answers "I want to buy this".
//
// `Enrolled` is true for the one case where no money is involved: a free
// course, which is granted on the spot and comes back with no order at all.
// The page reads that flag first and skips the QR entirely.
type CheckoutResponse struct {
	Order    *Order `json:"order"`
	Enrolled bool   `json:"enrolled"`
	// only set when Enrolled was decided here, so the page's count can move
	EnrollmentCount int `json:"enrollment_count"`
}

// OrderResponse is one order's current state, polled by the checkout page.
type OrderResponse struct {
	Order Order `json:"order"`
	// True once the payment has been honoured with access. Distinct from
	// `status == "paid"`: the page waits for the enrolment, not the money.
	Enrolled bool `json:"enrolled"`
}
