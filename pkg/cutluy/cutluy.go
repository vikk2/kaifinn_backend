// Package cutluy talks to CutLuy, the Bakong KHQR gateway the course checkout
// is built on. https://cutluy.com/docs
//
// The whole surface is three calls: create a payment, read one back, and verify
// that a webhook really came from CutLuy. Everything above this package deals
// in orders and enrolments and never in HTTP.
package cutluy

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://cutluy.com/v1"
	requestTimeout = 12 * time.Second
	maxBodyBytes   = 1 << 20

	// How far a webhook's timestamp may be from now before it is refused. Long
	// enough for a slow delivery, short enough that a signature scraped from a
	// log is useless by the time anyone finds it.
	signatureTolerance = 5 * time.Minute
)

// The lifecycle CutLuy reports. `paid`, `expired` and `failed` are terminal —
// nothing moves an order out of them.
const (
	StatusPending = "pending"
	StatusScanned = "scanned"
	StatusPaid    = "paid"
	StatusExpired = "expired"
	StatusFailed  = "failed"
)

// Webhook event types, each carrying the payment it is about.
const (
	EventCompleted = "payment.completed"
	EventScanned   = "payment.scanned"
	EventExpired   = "payment.expired"
	EventFailed    = "payment.failed"
)

// ErrNotConfigured is what every call returns when CUTLUY_API_KEY is unset —
// which is the state of any checkout on a machine without gateway credentials.
// Reported rather than panicked on, so the rest of the app still runs.
var ErrNotConfigured = errors.New("cutluy: CUTLUY_API_KEY is not set")

// ErrBadSignature covers every way a webhook can fail to prove itself: a
// missing header, a malformed one, a stale timestamp, or a digest that does not
// match. They are one error on purpose — the caller's only correct response to
// any of them is 400 and no state change, and distinguishing them in a reply
// would tell a forger which part to fix.
var ErrBadSignature = errors.New("cutluy: webhook signature is not valid")

// Payment is CutLuy's view of one KHQR charge.
//
// `Amount` is a string in their JSON, and stays one here: it is a decimal, and
// putting it through a float64 on the way past would be the one place in the
// money path that rounds.
type Payment struct {
	ID          string  `json:"id"`
	Status      string  `json:"status"`
	Amount      string  `json:"amount"`
	Currency    string  `json:"currency"`
	ReferenceID *string `json:"reference_id"`
	QRString    string  `json:"qr_string"`
	CheckoutURL string  `json:"checkout_url"`
	ApprovedAt  *string `json:"approved_at"`
	CreatedAt   string  `json:"created_at"`
	ExpiresAt   string  `json:"expires_at"`
}

// AmountFloat parses Amount for comparison against what we recorded. Only ever
// used to check that the gateway charged what we asked for — never to decide
// what to charge.
func (p *Payment) AmountFloat() (float64, error) {
	return strconv.ParseFloat(p.Amount, 64)
}

// ExpiresAtTime is the moment the QR stops being scannable, or the zero time if
// CutLuy sent something unparseable — which the caller treats as "no deadline
// we can trust" rather than "already expired".
func (p *Payment) ExpiresAtTime() time.Time {
	t, err := time.Parse(time.RFC3339, p.ExpiresAt)
	if err != nil {
		return time.Time{}
	}
	return t
}

// Event is one webhook delivery.
type Event struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Created string `json:"created"`
	Data    struct {
		Payment Payment `json:"payment"`
	} `json:"data"`
}

// APIError is a non-2xx answer, kept whole so the caller can tell a declined
// payment from a broken key from an exhausted quota.
type APIError struct {
	StatusCode int
	Code       string `json:"error"`
	Message    string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("cutluy: %d %s: %s", e.StatusCode, e.Code, e.Message)
}

type Client struct {
	baseURL string
	apiKey  string
	secret  string
	http    *http.Client
}

// NewClient reads its credentials from the environment once, at startup.
// A client with no key is still returned: it answers ErrNotConfigured to every
// call, which is a 502 on one endpoint rather than a server that will not boot.
func NewClient() *Client {
	base := strings.TrimSuffix(os.Getenv("CUTLUY_BASE_URL"), "/")
	if base == "" {
		base = defaultBaseURL
	}

	return &Client{
		baseURL: base,
		apiKey:  os.Getenv("CUTLUY_API_KEY"),
		secret:  os.Getenv("CUTLUY_WEBHOOK_SECRET"),
		http:    &http.Client{Timeout: requestTimeout},
	}
}

// Configured reports whether this client can actually reach CutLuy.
func (c *Client) Configured() bool { return c.apiKey != "" }

// CreateParams is one charge to open.
//
// IdempotencyKey is what stops a retried checkout — a double swipe, a request
// that timed out after CutLuy had already acted — from opening a second
// payment. It is derived from the order, so the same order always sends the
// same key.
type CreateParams struct {
	Amount         float64        `json:"amount"`
	ReferenceID    string         `json:"reference_id,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
	IdempotencyKey string         `json:"idempotency_key,omitempty"`
}

// CreatePayment opens a KHQR charge and returns the QR to render.
func (c *Client) CreatePayment(params CreateParams) (*Payment, error) {
	return c.payment(http.MethodPost, "/payments", params)
}

// GetPayment reads a payment back. This is the reconciliation path: the webhook
// is how a payment is normally learned about, and this is how an order that is
// still pending when someone looks at it gets a second opinion.
func (c *Client) GetPayment(id string) (*Payment, error) {
	return c.payment(http.MethodGet, "/payments/"+id, nil)
}

// payment decodes the one shape both single-payment endpoints answer in, and
// refuses anything that did not actually arrive as a payment.
//
// The empty-ID check is the point of this function. Decoding JSON into a struct
// whose fields do not match is not an error in Go — it succeeds and leaves the
// struct zeroed — so a response shaped even slightly differently from what is
// expected would sail through as a Payment with no id and no QR, and the caller
// would store an empty provider_payment_id against a real order. That order
// could then never be matched to a webhook or re-read, which is the worst
// failure this package has: money collected against a charge nothing can find.
// Better to fail loudly at the boundary.
//
// The `data` fallback is insurance of the same kind. CutLuy returns single
// payments at the top level and only wraps LISTS in `data`, so the first decode
// is the one that fires today; this simply means a future envelope change gets
// handled rather than silently zeroing every payment.
func (c *Client) payment(method, path string, body any) (*Payment, error) {
	var raw json.RawMessage
	if err := c.do(method, path, body, &raw); err != nil {
		return nil, err
	}

	var payment Payment
	if err := json.Unmarshal(raw, &payment); err != nil {
		return nil, fmt.Errorf("cutluy: decode payment: %w", err)
	}

	if payment.ID == "" {
		var wrapped struct {
			Data Payment `json:"data"`
		}
		if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Data.ID != "" {
			return &wrapped.Data, nil
		}

		return nil, fmt.Errorf("cutluy: %s %s answered without a payment id", method, path)
	}

	return &payment, nil
}

func (c *Client) do(method, path string, body any, out any) error {
	if !c.Configured() {
		return ErrNotConfigured
	}

	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("cutluy: encode request: %w", err)
		}
		reader = bytes.NewReader(encoded)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return fmt.Errorf("cutluy: build request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("cutluy: %s %s: %w", method, path, err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBodyBytes))
	if err != nil {
		return fmt.Errorf("cutluy: read response: %w", err)
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		apiErr := &APIError{StatusCode: res.StatusCode}
		// a gateway having a bad day answers in HTML, so a failed decode here
		// is not itself an error — the status code is the part that matters
		_ = json.Unmarshal(raw, apiErr)
		if apiErr.Code == "" {
			apiErr.Code = "http_" + strconv.Itoa(res.StatusCode)
		}
		return apiErr
	}

	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("cutluy: decode response: %w", err)
	}
	return nil
}

// VerifyWebhook checks that rawBody really is what CutLuy signed, and returns
// the event it carries.
//
// The body must be the bytes as received — re-encoding a decoded payload
// reorders keys and changes the digest, so the caller reads c.Body() and passes
// it straight through rather than binding first and marshalling back.
func (c *Client) VerifyWebhook(rawBody []byte, header string) (*Event, error) {
	if c.secret == "" {
		return nil, errors.New("cutluy: CUTLUY_WEBHOOK_SECRET is not set")
	}

	timestamp, digest, err := parseSignature(header)
	if err != nil {
		return nil, err
	}

	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return nil, ErrBadSignature
	}

	// Both directions: a signature from the past is a replay, and one from the
	// future is a clock nobody should be trusting either.
	age := time.Since(time.Unix(seconds, 0))
	if age > signatureTolerance || age < -signatureTolerance {
		return nil, ErrBadSignature
	}

	mac := hmac.New(sha256.New, []byte(c.secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(rawBody)
	expected := mac.Sum(nil)

	// hex.DecodeString before comparing, so a valid digest sent in the wrong
	// case still matches — and the comparison itself stays constant time,
	// because a byte-at-a-time one leaks how much of a guess was right.
	got, err := hex.DecodeString(digest)
	if err != nil || !hmac.Equal(expected, got) {
		return nil, ErrBadSignature
	}

	var event Event
	if err := json.Unmarshal(rawBody, &event); err != nil {
		return nil, fmt.Errorf("cutluy: decode webhook: %w", err)
	}
	return &event, nil
}

// parseSignature pulls t and v1 out of `t=<timestamp>,v1=<hex>`. Order is not
// assumed, and an unknown part is skipped rather than refused, so a future
// scheme version alongside v1 does not break this one.
func parseSignature(header string) (timestamp, digest string, err error) {
	for part := range strings.SplitSeq(header, ",") {
		key, value, found := strings.Cut(strings.TrimSpace(part), "=")
		if !found {
			continue
		}
		switch key {
		case "t":
			timestamp = value
		case "v1":
			digest = value
		}
	}

	if timestamp == "" || digest == "" {
		return "", "", ErrBadSignature
	}
	return timestamp, digest, nil
}
