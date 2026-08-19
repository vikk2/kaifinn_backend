package notifications

import (
	"fmt"

	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type NotificationRepo interface {
	List(userID int64, limit int) ([]Notification, *responses.ErrorResponse)
	UnreadCount(userID int64) (int64, *responses.ErrorResponse)
	MarkRead(userID, notificationID int64) *responses.ErrorResponse
	MarkAllRead(userID int64) *responses.ErrorResponse
	Delete(userID, notificationID int64) *responses.ErrorResponse
}

type NotificationRepoImpl struct {
	db_pool *sqlx.DB
}

func NewNotificationRepoImpl(db_pool *sqlx.DB) *NotificationRepoImpl {
	return &NotificationRepoImpl{db_pool: db_pool}
}

// Newest first, capped: this is a glance at what happened, not an archive.
// The actor is joined on so a renamed account reads correctly in old rows.
func (r *NotificationRepoImpl) List(userID int64, limit int) ([]Notification, *responses.ErrorResponse) {
	// non-nil so an empty list serialises to [] rather than null
	rows := []Notification{}

	query := `SELECT
			n.id, n.user_id, n.notification_type_id, n.subject, n.description,
			n.action, n.post_id, n.is_read, n.created_at, n.actor_id,
			u.username AS actor_username, u.avatar_url AS actor_avatar_url
		FROM tbl_notifications n
		LEFT JOIN tbl_users u ON u.id = n.actor_id
		WHERE n.user_id = $1 AND n.deleted_at IS NULL
		ORDER BY n.created_at DESC
		LIMIT $2`

	if err := r.db_pool.Select(&rows, query, userID, limit); err != nil {
		logs.NewCustomLog("NOTIF_DB_001", fmt.Sprintf("failed to list notifications for user %d: %v", userID, err), "error")
		return nil, &responses.ErrorResponse{MessageID: "fetch_notifications_failed", Err: err}
	}

	return rows, nil
}

func (r *NotificationRepoImpl) UnreadCount(userID int64) (int64, *responses.ErrorResponse) {
	var count int64
	query := `SELECT COUNT(*) FROM tbl_notifications
		WHERE user_id = $1 AND is_read = FALSE AND deleted_at IS NULL`

	if err := r.db_pool.Get(&count, query, userID); err != nil {
		logs.NewCustomLog("NOTIF_DB_002", fmt.Sprintf("failed to count unread for user %d: %v", userID, err), "error")
		return 0, &responses.ErrorResponse{MessageID: "fetch_notifications_failed", Err: err}
	}

	return count, nil
}

// The WHERE carries user_id, so one person cannot mark another's row read —
// the same guard delete and update use on posts.
func (r *NotificationRepoImpl) MarkRead(userID, notificationID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_notifications
		SET is_read = TRUE, read_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP, updated_by = $1
		WHERE id = $2 AND user_id = $1 AND deleted_at IS NULL`

	if _, err := r.db_pool.Exec(query, userID, notificationID); err != nil {
		logs.NewCustomLog("NOTIF_DB_003", fmt.Sprintf("failed to mark notification %d read: %v", notificationID, err), "error")
		return &responses.ErrorResponse{MessageID: "read_notification_failed", Err: err}
	}

	return nil
}

func (r *NotificationRepoImpl) MarkAllRead(userID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_notifications
		SET is_read = TRUE, read_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP, updated_by = $1
		WHERE user_id = $1 AND is_read = FALSE AND deleted_at IS NULL`

	if _, err := r.db_pool.Exec(query, userID); err != nil {
		logs.NewCustomLog("NOTIF_DB_004", fmt.Sprintf("failed to mark all read for user %d: %v", userID, err), "error")
		return &responses.ErrorResponse{MessageID: "read_notification_failed", Err: err}
	}

	return nil
}

// Soft delete, and only your own: the WHERE carries user_id, so one person
// cannot clear another's list.
func (r *NotificationRepoImpl) Delete(userID, notificationID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_notifications
		SET deleted_at = CURRENT_TIMESTAMP, deleted_by = $1
		WHERE id = $2 AND user_id = $1 AND deleted_at IS NULL`

	if _, err := r.db_pool.Exec(query, userID, notificationID); err != nil {
		logs.NewCustomLog("NOTIF_DB_005", fmt.Sprintf("failed to delete notification %d: %v", notificationID, err), "error")
		return &responses.ErrorResponse{MessageID: "delete_notification_failed", Err: err}
	}

	return nil
}
