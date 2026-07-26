package comments

import (
	// community
	"fmt"
	"database/sql"
	"errors"
	"github.com/jmoiron/sqlx"
	
	// internal
	"kaifinn-api/pkg/responses"
)

type CommentRepo interface {
	CreateComment(userID, postID int64, req CreateCommentRequest) (*Comment, *responses.ErrorResponse)
	GetCommentsByPostID(postID int64) ([]Comment, *responses.ErrorResponse)
	DeleteComment(commentID int64, userID int64) *responses.ErrorResponse
}

type CommentRepoImpl struct{
	db_pool *sqlx.DB
}

func NewCommentRepoImpl(db_pool *sqlx.DB) *CommentRepoImpl{
	return &CommentRepoImpl{
		db_pool: db_pool,
	}
}

func (r *CommentRepoImpl) CreateComment(userID, postID int64, req CreateCommentRequest) (*Comment, *responses.ErrorResponse){
	var comment Comment
	query := `WITH inserted AS (INSERT INTO tbl_comments (user_id, post_id, content, created_by) VALUES ($1, $2, $3, $4) RETURNING id, user_id, post_id, content, created_at, updated_at) SELECT i.id, i.user_id, i.post_id, i.content, i.created_at, u.username AS author_username, u.avatar_url AS author_avatar_url FROM inserted i JOIN tbl_users u ON u.id = i.user_id`

	err := r.db_pool.Get(&comment, query, userID, postID, req.Content, userID)
	if err != nil{
		return nil, &responses.ErrorResponse{
			MessageID: "create_comment_failed",
			Err: err,
		}
	}

	return &comment, nil
}

func (r *CommentRepoImpl) GetCommentsByPostID(postID int64) ([]Comment, *responses.ErrorResponse){
	var comments []Comment

	query := `SELECT c.id, c.user_id, c.post_id, c.content, c.created_at, u.username AS author_username, u.avatar_url AS author_avatar_url, c.updated_at FROM tbl_comments AS c JOIN tbl_users u ON u.id = c.user_id WHERE c.post_id = $1 AND c.deleted_at IS NULL ORDER BY c.created_at ASC`

	err := r.db_pool.Select(&comments, query, postID)
	if err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_comment_failed",
			Err: err,
		}
	}

	return comments, nil
}

func (r *CommentRepoImpl) DeleteComment(commentID int64, userID int64) *responses.ErrorResponse{
	query := `UPDATE tbl_comments SET deleted_by = $1, deleted_at = NOW() WHERE id = $2 AND user_id = $1 AND deleted_at IS NULL RETURNING id`

	var deleteID int64

	err := r.db_pool.Get(&deleteID, query, userID, commentID)
	if err != nil{
		if errors.Is(err, sql.ErrNoRows){
			return &responses.ErrorResponse{
				MessageID: "comment_not_found_or_not_owner",
				Err: fmt.Errorf("no comment deleted - either it doesn't exist or you don't own it"),
			}
		}
		return &responses.ErrorResponse{
			MessageID: "delete_comment_failed",
			Err: err,
		}
	}

	return nil
}
