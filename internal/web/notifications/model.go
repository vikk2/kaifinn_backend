package notifications

import "time"

// Notification is one line in the list: who did what, and where it leads.
//
// The author is joined on rather than stored as text, so a rename shows up
// everywhere at once — the same reason posts carry author_username on the row
// instead of a copy of the name.
type Notification struct {
	ID                 int64      `db:"id" json:"id"`
	UserID             int64      `db:"user_id" json:"user_id"`
	NotificationTypeID int16      `db:"notification_type_id" json:"notification_type_id"`
	Subject            *string    `db:"subject" json:"subject"`
	Description        *string    `db:"description" json:"description"`
	// where tapping it should land, e.g. "post:42"
	Action             *string    `db:"action" json:"action"`
	PostID             *int64     `db:"post_id" json:"post_id"`
	IsRead             bool       `db:"is_read" json:"is_read"`
	CreatedAt          time.Time  `db:"created_at" json:"created_at"`

	// who caused it — null for anything the system raises on its own
	ActorID        *int64  `db:"actor_id" json:"actor_id"`
	ActorUsername  *string `db:"actor_username" json:"actor_username"`
	ActorAvatarURL *string `db:"actor_avatar_url" json:"actor_avatar_url"`
}

type NotificationListResponse struct {
	Notifications []Notification `json:"notifications"`
	// what the badge shows, so the bell needs one request rather than two
	UnreadCount   int64          `json:"unread_count"`
}
