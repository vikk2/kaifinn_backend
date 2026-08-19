package comments

import (
	// community
	"fmt"
	"database/sql"
	"errors"
	"strings"
	"github.com/jmoiron/sqlx"
	
	// internal
	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/notify"
	"kaifinn-api/pkg/responses"
)

type CommentRepo interface {
	CreateComment(userID, postID int64, req CreateCommentRequest) (*Comment, *responses.ErrorResponse)
	GetCommentsByPostID(postID int64) ([]Comment, *responses.ErrorResponse)
	UpdateComment(commentID int64, userID int64, req UpdateCommentRequest) (*Comment, *responses.ErrorResponse)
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

	if comment.Participants == nil {
		comment.Participants = ParticipantList{}
	}

	var told int64

	if parentID != nil {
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

	notify.Mentions(r.db_pool, userID, postID, req.Content, told, excerpt,
		"mentioned you in a comment", false)

	return &comment, nil
}

func (r *CommentRepoImpl) GetCommentsByPostID(postID int64) ([]Comment, *responses.ErrorResponse){
	var comments []Comment

	query := `SELECT c.id, c.user_id, c.post_id, c.content, c.parent_id, c.created_at, c.updated_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url,
			(SELECT COUNT(*) FROM tbl_comments r WHERE r.parent_id = c.id AND r.deleted_at IS NULL) AS reply_count,
			(SELECT COALESCE(json_agg(json_build_object('user_id', p.user_id, 'username', p.username, 'avatar_url', p.avatar_url) ORDER BY p.first_at), '[]'::json)
				FROM (
					SELECT r.user_id, ru.username, ru.avatar_url, MIN(r.created_at) AS first_at
					FROM tbl_comments r
					JOIN tbl_users ru ON ru.id = r.user_id
					WHERE r.parent_id = c.id AND r.deleted_at IS NULL
					GROUP BY r.user_id, ru.username, ru.avatar_url
					ORDER BY first_at ASC
					LIMIT 3
				) p) AS participants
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

	query := `SELECT c.id, c.user_id, c.post_id, c.content, c.parent_id, c.created_at, c.updated_at, u.username AS author_username, u.avatar_url AS author_avatar_url FROM tbl_comments AS c JOIN tbl_users u ON u.id = c.user_id WHERE c.parent_id = $1 AND c.deleted_at IS NULL ORDER BY c.created_at ASC`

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

// Rewrites a comment's words. Ownership is enforced in the WHERE rather than by
// reading the row first: one statement that changes nothing when it is not yours
// cannot be raced between the check and the write.
//
// The author, the thread it sits in and its replies are all left alone — see
// UpdateCommentRequest for why the parent is not editable.
func (r *CommentRepoImpl) UpdateComment(commentID int64, userID int64, req UpdateCommentRequest) (*Comment, *responses.ErrorResponse){
	var comment Comment

	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, &responses.ErrorResponse{
			MessageID: "comment_would_be_empty",
			Err: errors.New("a comment cannot be emptied - delete it instead"),
		}
	}

	query := `WITH updated AS (
			UPDATE tbl_comments
			SET content = $1, updated_at = NOW(), updated_by = $2
			WHERE id = $3 AND user_id = $2 AND deleted_at IS NULL
			RETURNING id, user_id, post_id, content, parent_id, created_at, updated_at
		)
		SELECT c.id, c.user_id, c.post_id, c.content, c.parent_id, c.created_at, c.updated_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url
		FROM updated c
		JOIN tbl_users u ON u.id = c.user_id`

	if err := r.db_pool.Get(&comment, query, content, userID, commentID); err != nil{
		if errors.Is(err, sql.ErrNoRows){
			logs.NewCustomLog("COMMENT_DB_009", fmt.Sprintf("user %d could not edit comment %d: missing or not owner", userID, commentID), "warn")
			return nil, &responses.ErrorResponse{
				MessageID: "comment_not_found_or_not_owner",
				Err: fmt.Errorf("no comment updated - either it doesn't exist or you don't own it"),
			}
		}
		logs.NewCustomLog("COMMENT_DB_010", fmt.Sprintf("failed to update comment %d for user %d: %v", commentID, userID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "update_comment_failed",
			Err: err,
		}
	}

	// An excerpt, for the same reason CreateComment takes one.
	excerpt := content
	if len([]rune(excerpt)) > 80 {
		excerpt = string([]rune(excerpt)[:80])
	}

	// An edit that adds an @name notifies them, exactly as UpdatePost does for a
	// post. No Comment/Reply notification though: the thread was already
	// announced when the comment was written, and announcing it again would ring
	// twice for one comment.
	notify.Mentions(r.db_pool, userID, comment.PostID, content, 0, excerpt,
		"mentioned you in a comment", false)

	// the list shape carries these; an edit changes neither
	if comment.Participants == nil {
		comment.Participants = ParticipantList{}
	}

	return &comment, nil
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
