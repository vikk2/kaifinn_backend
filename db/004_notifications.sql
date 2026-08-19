-- Notifications: "X liked your post", "Y started following you".
--
-- The COLUMN NAMES ARE NOT A FREE CHOICE. configs/database/database.go already
-- listens on the channel below and unmarshals the payload into its Notification
-- struct (subject, context, icon_id, notification_type_id, description,
-- action), then hands it to the websocket manager. That plumbing was written
-- before this table existed; the table is shaped to fit it rather than the
-- other way round, so live delivery works without touching that file.
--
-- Everything after `action` is ours: who did it, what it was done to, and
-- whether it has been read.

BEGIN;

CREATE TABLE IF NOT EXISTS tbl_notifications (
    id                   BIGSERIAL PRIMARY KEY,
    -- who is being told
    user_id              BIGINT NOT NULL REFERENCES tbl_users (id),

    -- the fields the existing listener expects
    subject              TEXT,
    context              TEXT,
    icon_id              INTEGER   DEFAULT 0,
    -- 1 like, 2 comment, 3 follow, 4 share, 5 reply — see pkg/constants
    notification_type_id SMALLINT NOT NULL,
    description          TEXT,
    -- where tapping it should land, e.g. "post:42" or "profile:7"
    action               TEXT,

    -- who caused it. Null for anything the system itself raises.
    actor_id             BIGINT REFERENCES tbl_users (id),
    -- what it happened to, when that is a post
    post_id              BIGINT REFERENCES tbl_posts (id),

    is_read              BOOLEAN   DEFAULT FALSE,
    read_at              TIMESTAMP,

    created_by           BIGINT,
    created_at           TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_by           BIGINT,
    updated_at           TIMESTAMP,
    deleted_by           BIGINT,
    deleted_at           TIMESTAMP
);

-- the list is "mine, newest first, not deleted", which is one index
CREATE INDEX IF NOT EXISTS idx_notifications_user_created
    ON tbl_notifications (user_id, created_at DESC) WHERE deleted_at IS NULL;

-- the badge asks only "how many of mine are unread"
CREATE INDEX IF NOT EXISTS idx_notifications_unread
    ON tbl_notifications (user_id) WHERE is_read = FALSE AND deleted_at IS NULL;

-- Fires the channel the Go listener is already sitting on, in exactly the
-- shape it unmarshals: {"topic": ..., "data": {"notification": {...}}}.
--
-- pg_notify has an 8000-byte payload limit, so this sends the notification
-- itself and nothing else — the client has the id and can fetch the rest.
CREATE OR REPLACE FUNCTION notify_user_notification() RETURNS TRIGGER AS $$
DECLARE
    payload TEXT;
BEGIN
    payload := json_build_object(
        'topic', 'user_notification',
        'data', json_build_object(
            'notification', json_build_object(
                'id', NEW.id,
                'user_id', NEW.user_id,
                'subject', COALESCE(NEW.subject, ''),
                'context', COALESCE(NEW.context, ''),
                'icon_id', COALESCE(NEW.icon_id, 0),
                'notification_type_id', NEW.notification_type_id,
                'description', COALESCE(NEW.description, ''),
                'updated_at', COALESCE(NEW.updated_at, NEW.created_at)::TEXT,
                'action', COALESCE(NEW.action, '')
            )
        )
    )::TEXT;

    PERFORM pg_notify('user_notification_inserts_or_updates', payload);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_notify_user_notification ON tbl_notifications;

CREATE TRIGGER trg_notify_user_notification
    AFTER INSERT OR UPDATE ON tbl_notifications
    FOR EACH ROW EXECUTE FUNCTION notify_user_notification();

COMMIT;
