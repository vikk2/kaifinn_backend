package follows

import (
	// community package
	"database/sql"
	"errors"
	"fmt"
	"github.com/jmoiron/sqlx"

	// internal package
	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/notify"
	"kaifinn-api/pkg/responses"
)

type FollowRepo interface {
	IsFollowing(followerID, followingID int64) (bool, *responses.ErrorResponse)
	AddFollow(followerID, followingID int64) *responses.ErrorResponse
	RemoveFollow(followerID, followingID int64) *responses.ErrorResponse
	CountFollowers(userID int64) (int64, *responses.ErrorResponse)
	CountFollowing(userID int64) (int64, *responses.ErrorResponse)
	ListFollowers(userID int64, viewerID int64, limit int) ([]FollowUser, *responses.ErrorResponse)
	ListFollowing(userID int64, viewerID int64, limit int) ([]FollowUser, *responses.ErrorResponse)
}

type FollowRepoImpl struct {
	db_pool *sqlx.DB
}

func NewFollowRepoImpl(db_pool *sqlx.DB) *FollowRepoImpl {
	return &FollowRepoImpl{
		db_pool: db_pool,
	}
}

func (r *FollowRepoImpl) IsFollowing(followerID, followingID int64) (bool, *responses.ErrorResponse) {
	var exists int

	query := `SELECT 1 FROM tbl_follows WHERE follower_id = $1 AND following_id = $2 AND deleted_at IS NULL`

	err := r.db_pool.Get(&exists, query, followerID, followingID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		logs.NewCustomLog("FOLLOW_DB_001", fmt.Sprintf("failed to check follow by user %d on user %d: %v", followerID, followingID, err), "error")
		return false, &responses.ErrorResponse{
			MessageID: "check_following_failed",
			Err:       err,
		}
	}

	return true, nil
}

// AddFollow ប្រើ ON CONFLICT ដូច like ដែរ៖ unfollow គឺជា soft delete,
func (r *FollowRepoImpl) AddFollow(followerID, followingID int64) *responses.ErrorResponse {
	query := `INSERT INTO tbl_follows (follower_id, following_id, created_by)
		VALUES ($1, $2, $1)
		ON CONFLICT (follower_id, following_id)
		DO UPDATE SET deleted_at = NULL, deleted_by = NULL,
			created_at = NOW(), created_by = $1`

	if _, err := r.db_pool.Exec(query, followerID, followingID); err != nil {
		logs.NewCustomLog("FOLLOW_DB_002", fmt.Sprintf("failed to add follow by user %d on user %d: %v", followerID, followingID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "add_follow_failed",
			Err:       err,
		}
	}

	notify.Follow(r.db_pool, followerID, followingID)

	return nil
}

func (r *FollowRepoImpl) RemoveFollow(followerID, followingID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_follows SET deleted_by = $1, deleted_at = NOW()
		WHERE follower_id = $1 AND following_id = $2 AND deleted_at IS NULL`

	if _, err := r.db_pool.Exec(query, followerID, followingID); err != nil {
		logs.NewCustomLog("FOLLOW_DB_003", fmt.Sprintf("failed to remove follow by user %d on user %d: %v", followerID, followingID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "remove_follow_failed",
			Err:       err,
		}
	}

	return nil
}

// CountFollowers រាប់អ្នកដែល follow userID
func (r *FollowRepoImpl) CountFollowers(userID int64) (int64, *responses.ErrorResponse) {
	var count int64
	query := `SELECT COUNT(*) FROM tbl_follows WHERE following_id = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&count, query, userID); err != nil {
		logs.NewCustomLog("FOLLOW_DB_004", fmt.Sprintf("failed to count followers for user %d: %v", userID, err), "error")
		return 0, &responses.ErrorResponse{
			MessageID: "count_followers_failed",
			Err:       err,
		}
	}

	return count, nil
}

// CountFollowing រាប់អ្នកដែល userID follow
func (r *FollowRepoImpl) CountFollowing(userID int64) (int64, *responses.ErrorResponse) {
	var count int64
	query := `SELECT COUNT(*) FROM tbl_follows WHERE follower_id = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&count, query, userID); err != nil {
		logs.NewCustomLog("FOLLOW_DB_005", fmt.Sprintf("failed to count following for user %d: %v", userID, err), "error")
		return 0, &responses.ErrorResponse{
			MessageID: "count_following_failed",
			Err:       err,
		}
	}

	return count, nil
}

func (r *FollowRepoImpl) ListFollowers(userID int64, viewerID int64, limit int) ([]FollowUser, *responses.ErrorResponse) {
	users := []FollowUser{}

	query := `SELECT u.id, u.first_name, u.last_name, u.username, u.avatar_url,
			EXISTS (
				SELECT 1 FROM tbl_follows vf
				WHERE vf.follower_id = $2 AND vf.following_id = u.id AND vf.deleted_at IS NULL
			) AS is_following
		FROM tbl_follows f
		JOIN tbl_users u ON u.id = f.follower_id
		WHERE f.following_id = $1 AND f.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY f.created_at DESC
		LIMIT $3`

	if err := r.db_pool.Select(&users, query, userID, viewerID, limit); err != nil {
		logs.NewCustomLog("FOLLOW_DB_006", fmt.Sprintf("failed to list followers for user %d: %v", userID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "list_followers_failed",
			Err:       err,
		}
	}

	return users, nil
}

func (r *FollowRepoImpl) ListFollowing(userID int64, viewerID int64, limit int) ([]FollowUser, *responses.ErrorResponse) {
	users := []FollowUser{}

	query := `SELECT u.id, u.first_name, u.last_name, u.username, u.avatar_url,
			EXISTS (
				SELECT 1 FROM tbl_follows vf
				WHERE vf.follower_id = $2 AND vf.following_id = u.id AND vf.deleted_at IS NULL
			) AS is_following
		FROM tbl_follows f
		JOIN tbl_users u ON u.id = f.following_id
		WHERE f.follower_id = $1 AND f.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY f.created_at DESC
		LIMIT $3`

	if err := r.db_pool.Select(&users, query, userID, viewerID, limit); err != nil {
		logs.NewCustomLog("FOLLOW_DB_007", fmt.Sprintf("failed to list following for user %d: %v", userID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "list_following_failed",
			Err:       err,
		}
	}

	return users, nil
}
