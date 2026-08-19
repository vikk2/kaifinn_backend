package articles

import (
	"database/sql"
	"errors"
	"fmt"
	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type ArticleRepo interface {
	ArticleFeed(viewerID int64) ([]ArticleSummary, *responses.ErrorResponse)
	ShowArticleDetail(articleID int64, viewerID int64) (*Article, *responses.ErrorResponse)
	BumpViewCount(articleID int64) *responses.ErrorResponse
	IsLiked(userID, articleID int64) (bool, *responses.ErrorResponse)
	AddLike(userID, articleID int64) *responses.ErrorResponse
	RemoveLike(userID, articleID int64) *responses.ErrorResponse
	CountLikes(articleID int64) (int64, *responses.ErrorResponse)
	CreateComment(userID, articleID int64, req CreateArticleCommentRequest) (*ArticleComment, *responses.ErrorResponse)
	ListComments(articleID int64) ([]ArticleComment, *responses.ErrorResponse)
	DeleteComment(userID, commentID int64) *responses.ErrorResponse
}

type ArticleRepoImpl struct {
	db_pool *sqlx.DB
}

func NewArticleRepoImpl(db_pool *sqlx.DB) *ArticleRepoImpl {
	return &ArticleRepoImpl{
		db_pool: db_pool,
	}
}

// counts រាប់តាម aggregate join ដូច post — គ្មាន column like_count ក្នុងតារាង
const articleCounts = `
	LEFT JOIN (
		SELECT article_id, COUNT(*) AS like_count
		FROM tbl_article_likes WHERE deleted_at IS NULL GROUP BY article_id
	) lc ON lc.article_id = a.id
	LEFT JOIN (
		SELECT article_id, COUNT(*) AS comment_count
		FROM tbl_article_comments WHERE deleted_at IS NULL GROUP BY article_id
	) cc ON cc.article_id = a.id`

func (r *ArticleRepoImpl) ArticleFeed(viewerID int64) ([]ArticleSummary, *responses.ErrorResponse) {
	var articles []ArticleSummary

	// content មិនត្រូវបានទាញទេ — បញ្ជីមិនបង្ហាញវា ហើយវាធំជាងគេ
	query := `SELECT a.id, a.title, a.thumbnail_url, a.author_id, a.view_count, a.created_at,
			u.username AS author_username, u.first_name AS author_first_name,
			u.last_name AS author_last_name, u.avatar_url AS author_avatar_url,
			COALESCE(lc.like_count, 0) AS like_count,
			COALESCE(cc.comment_count, 0) AS comment_count,
			EXISTS (
				SELECT 1 FROM tbl_article_likes l
				WHERE l.user_id = $1 AND l.article_id = a.id AND l.deleted_at IS NULL
			) AS is_liked
		FROM tbl_articles a
		JOIN tbl_users u ON u.id = a.author_id` + articleCounts + `
		WHERE a.deleted_at IS NULL
		ORDER BY a.created_at DESC`

	if err := r.db_pool.Select(&articles, query, viewerID); err != nil {
		logs.NewCustomLog("ARTICLE_DB_001", fmt.Sprintf("failed to fetch articles: %v", err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_articles_failed",
			Err: err,
		}
	}

	return articles, nil
}

func (r *ArticleRepoImpl) ShowArticleDetail(articleID int64, viewerID int64) (*Article, *responses.ErrorResponse) {
	var article Article

	query := `SELECT a.id, a.title, a.content, a.thumbnail_url, a.author_id, a.view_count, a.created_at,
			u.username AS author_username, u.first_name AS author_first_name,
			u.last_name AS author_last_name, u.avatar_url AS author_avatar_url,
			COALESCE(lc.like_count, 0) AS like_count,
			COALESCE(cc.comment_count, 0) AS comment_count,
			EXISTS (
				SELECT 1 FROM tbl_article_likes l
				WHERE l.user_id = $2 AND l.article_id = a.id AND l.deleted_at IS NULL
			) AS is_liked
		FROM tbl_articles a
		JOIN tbl_users u ON u.id = a.author_id` + articleCounts + `
		WHERE a.id = $1 AND a.deleted_at IS NULL`

	if err := r.db_pool.Get(&article, query, articleID, viewerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logs.NewCustomLog("ARTICLE_DB_002", fmt.Sprintf("article %d not found", articleID), "warn")
			return nil, &responses.ErrorResponse{
				MessageID: "article_not_found",
				Err: err,
			}
		}
		logs.NewCustomLog("ARTICLE_DB_003", fmt.Sprintf("failed to fetch article %d: %v", articleID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_article_failed",
			Err: err,
		}
	}

	return &article, nil
}

// BumpViewCount មិនធ្វើឲ្យ request បរាជ័យទេ បើវាបរាជ័យ — អ្នកអានបានអានរួចហើយ
func (r *ArticleRepoImpl) BumpViewCount(articleID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_articles SET view_count = view_count + 1 WHERE id = $1 AND deleted_at IS NULL`

	if _, err := r.db_pool.Exec(query, articleID); err != nil {
		logs.NewCustomLog("ARTICLE_DB_004", fmt.Sprintf("failed to bump view count on article %d: %v", articleID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "bump_article_view_failed",
			Err: err,
		}
	}

	return nil
}

func (r *ArticleRepoImpl) IsLiked(userID, articleID int64) (bool, *responses.ErrorResponse) {
	var exists int

	query := `SELECT 1 FROM tbl_article_likes WHERE user_id = $1 AND article_id = $2 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&exists, query, userID, articleID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		logs.NewCustomLog("ARTICLE_DB_005", fmt.Sprintf("failed to check like by user %d on article %d: %v", userID, articleID, err), "error")
		return false, &responses.ErrorResponse{
			MessageID: "check_article_like_failed",
			Err: err,
		}
	}

	return true, nil
}

// AddLike ប្រើ ON CONFLICT ដូច like លើ post — unlike គឺជា soft delete
func (r *ArticleRepoImpl) AddLike(userID, articleID int64) *responses.ErrorResponse {
	query := `INSERT INTO tbl_article_likes (user_id, article_id, created_by)
		VALUES ($1, $2, $1)
		ON CONFLICT (user_id, article_id)
		DO UPDATE SET deleted_at = NULL, deleted_by = NULL,
			created_at = NOW(), created_by = $1`

	if _, err := r.db_pool.Exec(query, userID, articleID); err != nil {
		logs.NewCustomLog("ARTICLE_DB_006", fmt.Sprintf("failed to like article %d by user %d: %v", articleID, userID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "like_article_failed",
			Err: err,
		}
	}

	return nil
}

func (r *ArticleRepoImpl) RemoveLike(userID, articleID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_article_likes SET deleted_by = $1, deleted_at = NOW()
		WHERE user_id = $1 AND article_id = $2 AND deleted_at IS NULL`

	if _, err := r.db_pool.Exec(query, userID, articleID); err != nil {
		logs.NewCustomLog("ARTICLE_DB_007", fmt.Sprintf("failed to unlike article %d by user %d: %v", articleID, userID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "unlike_article_failed",
			Err: err,
		}
	}

	return nil
}

func (r *ArticleRepoImpl) CountLikes(articleID int64) (int64, *responses.ErrorResponse) {
	var count int64

	query := `SELECT COUNT(*) FROM tbl_article_likes WHERE article_id = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&count, query, articleID); err != nil {
		logs.NewCustomLog("ARTICLE_DB_008", fmt.Sprintf("failed to count likes on article %d: %v", articleID, err), "error")
		return 0, &responses.ErrorResponse{
			MessageID: "count_article_likes_failed",
			Err: err,
		}
	}

	return count, nil
}

// CreateComment ត្រឡប់ជួរដេកពេញវិញ ដើម្បីឲ្យ client បន្ថែមវាដោយមិនចាំបាច់ទាញម្តងទៀត
func (r *ArticleRepoImpl) CreateComment(userID, articleID int64, req CreateArticleCommentRequest) (*ArticleComment, *responses.ErrorResponse) {
	var comment ArticleComment

	query := `WITH inserted AS (
			INSERT INTO tbl_article_comments (user_id, article_id, content, parent_id, created_by)
			VALUES ($1, $2, $3, $4, $1)
			RETURNING id, user_id, article_id, content, parent_id, created_at
		)
		SELECT i.id, i.user_id, i.article_id, i.content, i.parent_id, i.created_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url
		FROM inserted i JOIN tbl_users u ON u.id = i.user_id`

	if err := r.db_pool.Get(&comment, query, userID, articleID, req.Content, req.ParentID); err != nil {
		logs.NewCustomLog("ARTICLE_DB_009", fmt.Sprintf("failed to comment on article %d by user %d: %v", articleID, userID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "create_article_comment_failed",
			Err: err,
		}
	}

	return &comment, nil
}

// ListComments ត្រឡប់តែ comment ដើម និង reply ជាមួយគ្នា ចាស់មុន — ការពិភាក្សា
// អាន​ពីលើចុះក្រោម មិនដូច feed ទេ
func (r *ArticleRepoImpl) ListComments(articleID int64) ([]ArticleComment, *responses.ErrorResponse) {
	var comments []ArticleComment

	query := `SELECT c.id, c.user_id, c.article_id, c.content, c.parent_id, c.created_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url
		FROM tbl_article_comments c
		JOIN tbl_users u ON u.id = c.user_id
		WHERE c.article_id = $1 AND c.deleted_at IS NULL
		ORDER BY c.created_at ASC`

	if err := r.db_pool.Select(&comments, query, articleID); err != nil {
		logs.NewCustomLog("ARTICLE_DB_010", fmt.Sprintf("failed to fetch comments on article %d: %v", articleID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_article_comments_failed",
			Err: err,
		}
	}

	return comments, nil
}

// DeleteComment មានលក្ខខណ្ឌ user_id — មានតែអ្នកសរសេរទេដែលអាចលុបវាបាន
func (r *ArticleRepoImpl) DeleteComment(userID, commentID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_article_comments SET deleted_by = $1, deleted_at = NOW()
		WHERE id = $2 AND user_id = $1 AND deleted_at IS NULL`

	result, err := r.db_pool.Exec(query, userID, commentID)
	if err != nil {
		logs.NewCustomLog("ARTICLE_DB_011", fmt.Sprintf("failed to delete article comment %d by user %d: %v", commentID, userID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "delete_article_comment_failed",
			Err: err,
		}
	}

	// គ្មានជួរដេកត្រូវបានប៉ះ មានន័យថាវាមិនមែនរបស់អ្នកទេ ឬវាបាត់ទៅហើយ
	rows, _ := result.RowsAffected()
	if rows == 0 {
		logs.NewCustomLog("ARTICLE_DB_012", fmt.Sprintf("article comment %d not deletable by user %d", commentID, userID), "warn")
		return &responses.ErrorResponse{
			MessageID: "article_comment_not_found",
			Err: sql.ErrNoRows,
		}
	}

	return nil
}
