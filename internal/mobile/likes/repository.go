package likes

import (
	"database/sql"
	"errors"
	"fmt"
	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/notify"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type LikeRepo interface{
	IsLiked(userID, postID int64) (bool, *responses.ErrorResponse)
	AddLike(userID, postID int64) *responses.ErrorResponse
	RemoveLike(userID, postID int64) *responses.ErrorResponse
	CountLikes(postID int64) (int64, *responses.ErrorResponse)
	ListLikers(postID int64, limit int) ([]Liker, *responses.ErrorResponse)
}

type LikeRepoImpl struct{
	db_pool *sqlx.DB
}

func NewLikeRepoImpl(db_pool *sqlx.DB) *LikeRepoImpl{
	return &LikeRepoImpl{
		db_pool: db_pool,
	}
}

func (r *LikeRepoImpl) IsLiked(userID, postID int64) (bool, *responses.ErrorResponse){
	var likeID int64

	query := `SELECT id FROM tbl_likes WHERE user_id = $1 AND post_id = $2 AND deleted_at IS NULL`

	err := r.db_pool.Get(&likeID, query, userID, postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows){
			return false, nil
		}
		logs.NewCustomLog("LIKE_DB_001", fmt.Sprintf("failed to check like by user %d on post %d: %v", userID, postID, err), "error")
		return false, &responses.ErrorResponse{
			MessageID: "check_liked_failed",
			Err: err,
		}
	}

	return true, nil
}

func (r *LikeRepoImpl) AddLike(userID, postID int64) *responses.ErrorResponse{
	query := `INSERT INTO tbl_likes (user_id, post_id, created_by)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, post_id) 
		DO UPDATE SET deleted_at = NULL, deleted_by = NULL, created_at = NOW()`

	if _, err := r.db_pool.Exec(query, userID, postID, userID); err != nil {
		logs.NewCustomLog("LIKE_DB_002", fmt.Sprintf("failed to add like by user %d on post %d: %v", userID, postID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "add_like_failed",
			Err: err,
		}
	}

	// after the like is recorded, never before: a notification about something
	// that did not happen is worse than a missing one
	notify.Like(r.db_pool, userID, postID)

	return nil
}

func (r *LikeRepoImpl) RemoveLike(userID, postID int64) *responses.ErrorResponse{
	query := `UPDATE tbl_likes SET deleted_by = $1, deleted_at = NOW() WHERE user_id = $1 AND post_id = $2 AND deleted_at IS NULL`

	if _, err := r.db_pool.Exec(query, userID, postID); err != nil {
		logs.NewCustomLog("LIKE_DB_003", fmt.Sprintf("failed to remove like by user %d on post %d: %v", userID, postID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "remove_like_failed",
			Err: err,
		}
	}

	return nil
}

func (r *LikeRepoImpl) CountLikes(postID int64) (int64, *responses.ErrorResponse){
	var likeCount int64
	query := `SELECT COUNT(*) FROM tbl_likes WHERE post_id = $1 AND deleted_at IS NULL`

	err := r.db_pool.Get(&likeCount, query, postID)
	if err != nil {
		logs.NewCustomLog("LIKE_DB_004", fmt.Sprintf("failed to count likes for post %d: %v", postID, err), "error")
		return 0, &responses.ErrorResponse{
			MessageID: "count_like_failed",
			Err: err,
		}
	}

	return likeCount, nil
}

// ListLikers ត្រឡប់អ្នក like ថ្មីៗ​ បំផុតមុនគេ, កំណត់ត្រឹម limit ព្រោះ UI បង្ហាញតែ avatar ពីរបី
func (r *LikeRepoImpl) ListLikers(postID int64, limit int) ([]Liker, *responses.ErrorResponse){
	likers := []Liker{}

	query := `SELECT u.id, u.username, u.avatar_url
		FROM tbl_likes l
		JOIN tbl_users u ON u.id = l.user_id
		WHERE l.post_id = $1 AND l.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY l.created_at DESC
		LIMIT $2`

	if err := r.db_pool.Select(&likers, query, postID, limit); err != nil {
		logs.NewCustomLog("LIKE_DB_005", fmt.Sprintf("failed to list likers for post %d: %v", postID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "list_likers_failed",
			Err: err,
		}
	}

	return likers, nil
}
