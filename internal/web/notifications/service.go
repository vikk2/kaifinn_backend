package notifications

import (
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

// How many a single fetch returns. A glance, not an archive — and without
// paging on the clients yet, an unbounded list would only grow.
const listLimit = 50

type NotificationService interface {
	List(userID int64) (*NotificationListResponse, *responses.ErrorResponse)
	MarkRead(userID, notificationID int64) *responses.ErrorResponse
	MarkAllRead(userID int64) *responses.ErrorResponse
	Delete(userID, notificationID int64) *responses.ErrorResponse
}

type NotificationServiceImpl struct {
	Repo NotificationRepo
}

func NewNotificationServiceImpl(db_pool *sqlx.DB) *NotificationServiceImpl {
	return &NotificationServiceImpl{
		Repo: NewNotificationRepoImpl(db_pool),
	}
}

// The list and the badge in one call: every screen that shows one shows the
// other, and two round trips for that would be two chances to disagree.
func (s *NotificationServiceImpl) List(userID int64) (*NotificationListResponse, *responses.ErrorResponse) {
	rows, resp_err := s.Repo.List(userID, listLimit)
	if resp_err != nil {
		return nil, resp_err
	}

	unread, resp_err := s.Repo.UnreadCount(userID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &NotificationListResponse{Notifications: rows, UnreadCount: unread}, nil
}

func (s *NotificationServiceImpl) MarkRead(userID, notificationID int64) *responses.ErrorResponse {
	return s.Repo.MarkRead(userID, notificationID)
}

func (s *NotificationServiceImpl) MarkAllRead(userID int64) *responses.ErrorResponse {
	return s.Repo.MarkAllRead(userID)
}

func (s *NotificationServiceImpl) Delete(userID, notificationID int64) *responses.ErrorResponse {
	return s.Repo.Delete(userID, notificationID)
}
