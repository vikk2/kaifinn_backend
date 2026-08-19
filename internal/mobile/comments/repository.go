package comments

import (
	// community
	"fmt"
	"database/sql"
	"errors"
	"github.com/jmoiron/sqlx"
	
	// internal
	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/notify"
	"kaifinn-api/pkg/responses"
)

type CommentRepo interface {
	CreateComment(userID, postID int64, req CreateCommentRequest) (*Comment, *responses.ErrorResponse)
	GetCommentsByPostID(postID int64) ([]Comment, *responses.ErrorResponse)
	GetRepliesByCommentID(commentID int64) ([]Comment, *responses.ErrorResponse)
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

	// មាន reply តែមួយថ្នាក់ទេ៖ ការ reply ទៅលើ reply ត្រូវភ្ជាប់ទៅ comment ដើមវិញ
	parentID := req.ParentID
	if parentID != nil {
		var rootID int64
		lookup := `SELECT COALESCE(parent_id, id) FROM tbl_comments WHERE id = $1 AND post_id = $2 AND deleted_at IS NULL`
		if err := r.db_pool.Get(&rootID, lookup, *parentID, postID); err != nil {
			if errors.Is(err, sql.ErrNoRows){
				logs.NewCustomLog("COMMENT_DB_005", fmt.Sprintf("parent comment %d not found on post %d", *parentID, postID), "warn")
				return nil, &responses.ErrorResponse{
					MessageID: "parent_comment_not_found",
					Err: fmt.Errorf("parent comment does not exist on this post"),
				}
			}
			logs.NewCustomLog("COMMENT_DB_006", fmt.Sprintf("failed to resolve parent comment %d on post %d: %v", *parentID, postID, err), "error")
			return nil, &responses.ErrorResponse{
				MessageID: "create_comment_failed",
				Err: err,
			}
		}
		parentID = &rootID
	}

	query := `WITH inserted AS (INSERT INTO tbl_comments (user_id, post_id, content, created_by, parent_id) VALUES ($1, $2, $3, $4, $5) RETURNING id, user_id, post_id, content, parent_id, created_at, updated_at) SELECT i.id, i.user_id, i.post_id, i.content, i.parent_id, i.created_at, i.updated_at, u.username AS author_username, u.avatar_url AS author_avatar_url FROM inserted i JOIN tbl_users u ON u.id = i.user_id`

	err := r.db_pool.Get(&comment, query, userID, postID, req.Content, userID, parentID)
	if err != nil{
		logs.NewCustomLog("COMMENT_DB_001", fmt.Sprintf("failed to insert comment by user %d on post %d: %v", userID, postID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "create_comment_failed",
			Err: err,
		}
	}

	// An excerpt, not the whole comment: this is a line in a list, and
	// pg_notify has 8000 bytes to work with when live delivery is switched on.
	excerpt := req.Content
	if len([]rune(excerpt)) > 80 {
		excerpt = string([]rune(excerpt)[:80])
	}

	// Who hears about the comment itself. Kept, so the mention pass below does
	// not tell the same person about the same comment twice.
	var told int64

	if parentID != nil {
		// a reply tells the person being replied to, not the post's author —
		// they already heard about the comment it hangs from
		var parentAuthor int64
		lookup := `SELECT user_id FROM tbl_comments WHERE id = $1 AND deleted_at IS NULL`
		if err := r.db_pool.Get(&parentAuthor, lookup, *parentID); err == nil {
			told = parentAuthor
			notify.Reply(r.db_pool, userID, parentAuthor, postID, excerpt)
		}
	} else {
		told = notify.PostOwner(r.db_pool, postID)
		notify.Comment(r.db_pool, userID, postID, excerpt)
	}

	// Replies are flat, so answering a reply attaches to the ROOT comment and
	// names the person instead. They hear about it here or not at all.
	notify.Mentions(r.db_pool, userID, postID, req.Content, told, excerpt,
		"mentioned you in a comment", false)

	return &comment, nil
}

func (r *CommentRepoImpl) GetCommentsByPostID(postID int64) ([]Comment, *responses.ErrorResponse){
	var comments []Comment

	// បង្ហាញតែ comment ដើម ព្រមទាំងចំនួន reply របស់វា
	query := `SELECT c.id, c.user_id, c.post_id, c.content, c.parent_id, c.created_at, c.updated_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url,
			(SELECT COUNT(*) FROM tbl_comments r WHERE r.parent_id = c.id AND r.deleted_at IS NULL) AS reply_count
		FROM tbl_comments AS c
		JOIN tbl_users u ON u.id = c.user_id
		WHERE c.post_id = $1 AND c.parent_id IS NULL AND c.deleted_at IS NULL
		ORDER BY c.created_at ASC`

	err := r.db_pool.Select(&comments, query, postID)
	if err != nil {
		logs.NewCustomLog("COMMENT_DB_002", fmt.Sprintf("failed to fetch comments for post %d: %v", postID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_comment_failed",
			Err: err,
		}
	}

	return comments, nil
}

func (r *CommentRepoImpl) GetRepliesByCommentID(commentID int64) ([]Comment, *responses.ErrorResponse){
	var replies []Comment

	query := `SELECT c.id, c.user_id, c.post_id, c.content, c.parent_id, c.created_at, c.updated_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url
		FROM tbl_comments AS c
		JOIN tbl_users u ON u.id = c.user_id
		WHERE c.parent_id = $1 AND c.deleted_at IS NULL
		ORDER BY c.created_at ASC`

	err := r.db_pool.Select(&replies, query, commentID)
	if err != nil {
		logs.NewCustomLog("COMMENT_DB_007", fmt.Sprintf("failed to fetch replies for comment %d: %v", commentID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_reply_failed",
			Err: err,
		}
	}

	return replies, nil
}

func (r *CommentRepoImpl) DeleteComment(commentID int64, userID int64) *responses.ErrorResponse{
	query := `UPDATE tbl_comments SET deleted_by = $1, deleted_at = NOW() WHERE id = $2 AND user_id = $1 AND deleted_at IS NULL RETURNING id`

	var deleteID int64

	err := r.db_pool.Get(&deleteID, query, userID, commentID)
	if err != nil{
		if errors.Is(err, sql.ErrNoRows){
			logs.NewCustomLog("COMMENT_DB_003", fmt.Sprintf("user %d could not delete comment %d: missing or not owner", userID, commentID), "warn")
			return &responses.ErrorResponse{
				MessageID: "comment_not_found_or_not_owner",
				Err: fmt.Errorf("no comment deleted - either it doesn't exist or you don't own it"),
			}
		}
		logs.NewCustomLog("COMMENT_DB_004", fmt.Sprintf("failed to delete comment %d for user %d: %v", commentID, userID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "delete_comment_failed",
			Err: err,
		}
	}

	// កុំទុក replies ជា orphan នៅពេល comment ដើមត្រូវលុប
	replies := `UPDATE tbl_comments SET deleted_by = $1, deleted_at = NOW() WHERE parent_id = $2 AND deleted_at IS NULL`
	if _, err := r.db_pool.Exec(replies, userID, commentID); err != nil {
		logs.NewCustomLog("COMMENT_DB_008", fmt.Sprintf("failed to cascade-delete replies of comment %d: %v", commentID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "delete_comment_failed",
			Err: err,
		}
	}

	return nil
}
