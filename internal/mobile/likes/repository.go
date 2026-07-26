package likes

import (
	"database/sql"
	"errors"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type LikeRepo interface{
	IsLiked(userID, postID int64) (bool, *responses.ErrorResponse)
	AddLike(userID, postID int64) *responses.ErrorResponse
	RemoveLike(userID, postID int64) *responses.ErrorResponse
	CountLikes(postID int64) (int64, *responses.ErrorResponse)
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
		return &responses.ErrorResponse{
			MessageID: "add_like_failed",
			Err: err,
		}
	}

	return nil
}

func (r *LikeRepoImpl) RemoveLike(userID, postID int64) *responses.ErrorResponse{
	query := `UPDATE tbl_likes SET deleted_by = $1, deleted_at = NOW() WHERE user_id = $1 AND post_id = $2 AND deleted_at IS NULL`

	if _, err := r.db_pool.Exec(query, userID, postID); err != nil {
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
		return 0, &responses.ErrorResponse{
			MessageID: "count_like_failed",
			Err: err,
		}
	}

	return likeCount, nil
}