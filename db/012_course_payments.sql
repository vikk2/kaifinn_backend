-- Paying for a course.
--
-- Until now `price` was a number the page printed and nothing else: swiping
-- EnrollSwipe called POST /courses/:id/enroll, which inserted the enrolment
-- there and then. Every paid course was free to anyone who swiped.
--
-- An order is the record of an intent to buy, created BEFORE the money moves
-- and outliving the attempt either way. It is deliberately not merged into
-- tbl_course_enrollments: an enrolment is one fact ("this person may watch
-- this"), while an order is a history of attempts, most of which never become
-- enrolments. Keeping them apart also means the paywall reads the same way it
-- always has — an enrolment row — and only the way that row is created changed.
--
-- MONEY
--
-- `amount` is NUMERIC, never a float. tbl_courses.price is what it was, and the
-- price is copied onto the order at checkout rather than joined at read time:
-- what someone paid must not move when the course is repriced.
--
-- PROVIDER
--
-- CutLuy (Bakong KHQR). `provider` is a column rather than an assumption so a
-- second gateway is a new value, not a migration. `provider_payment_id` is what
-- the webhook arrives carrying, so it is the unique key the callback looks the
-- order up by.

BEGIN;

CREATE TABLE IF NOT EXISTS tbl_course_orders (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL,
    course_id   BIGINT NOT NULL REFERENCES tbl_courses (id),

    -- what was actually charged, frozen at checkout
    amount      NUMERIC(10, 2) NOT NULL,
    currency    VARCHAR(3) NOT NULL DEFAULT 'USD',

    -- pending | scanned | paid | expired | failed | canceled
    --
    -- The first five mirror CutLuy's own vocabulary so a status never has to be
    -- translated on the way in. `canceled` is ours: an order the buyer walked
    -- away from before the gateway had an opinion.
    status      VARCHAR(16) NOT NULL DEFAULT 'pending',

    provider    VARCHAR(20) NOT NULL DEFAULT 'cutluy',
    -- null only in the instant between our INSERT and the gateway's answer
    provider_payment_id VARCHAR(120),

    -- The KHQR payload to render, and the gateway's own hosted page as a way
    -- through for anyone whose camera is on the same device as the screen.
    -- Both are reissued with a new order once `expires_at` passes.
    qr_string    TEXT,
    checkout_url TEXT,

    expires_at  TIMESTAMP,
    paid_at     TIMESTAMP,

    created_by  BIGINT,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_by  BIGINT,
    updated_at  TIMESTAMP,
    deleted_by  BIGINT,
    deleted_at  TIMESTAMP
);

-- The callback's only handle on the order. Unique so a webhook delivered twice
-- cannot match two rows, and so a retried creation cannot fork the order.
CREATE UNIQUE INDEX IF NOT EXISTS idx_course_orders_provider_payment
    ON tbl_course_orders (provider_payment_id)
    WHERE provider_payment_id IS NOT NULL;

-- "has this person paid for this course", asked on every enrolment attempt,
-- and "does this person already have a live order for it", asked on every
-- checkout so a second swipe resumes the first QR instead of billing twice.
CREATE INDEX IF NOT EXISTS idx_course_orders_user_course
    ON tbl_course_orders (user_id, course_id, status);

-- Webhooks arrive at least once, not exactly once: CutLuy retries anything it
-- does not get a 2xx for, and a retry after a slow-but-successful handling is
-- indistinguishable from a first delivery. Recording the event id and letting
-- the primary key reject the second one is what makes granting access
-- idempotent — without it a redelivered payment.completed would enrol twice and
-- bump enrollment_count twice.
CREATE TABLE IF NOT EXISTS tbl_payment_events (
    event_id    VARCHAR(120) PRIMARY KEY,
    order_id    BIGINT REFERENCES tbl_course_orders (id),
    type        VARCHAR(40) NOT NULL,
    received_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMIT;
