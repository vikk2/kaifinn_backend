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
	CreateArticle(authorID int64, req CreateArticleRequest) (*Article, *responses.ErrorResponse)
	UpdateArticle(articleID, authorID int64, req UpdateArticleRequest) (*Article, *responses.ErrorResponse)
	DeleteArticle(articleID, authorID int64) *responses.ErrorResponse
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


func (r *ArticleRepoImpl) CreateArticle(authorID int64, req CreateArticleRequest) (*Article, *responses.ErrorResponse) {
	var article Article

	query := `WITH inserted AS (
			INSERT INTO tbl_articles (title, content, thumbnail_url, author_id, created_by)
			VALUES ($1, $2, NULLIF($3, ''), $4, $4)
			RETURNING id, title, content, thumbnail_url, author_id, view_count, created_at
		)
		SELECT i.id, i.title, i.content, i.thumbnail_url, i.author_id, i.view_count, i.created_at,
			u.username AS author_username,
			u.first_name AS author_first_name, u.last_name AS author_last_name,
			u.avatar_url AS author_avatar_url,
			0::bigint AS like_count,
			0::bigint AS comment_count,
			FALSE AS is_liked
		FROM inserted i JOIN tbl_users u ON u.id = i.author_id`

	if err := r.db_pool.Get(&article, query, req.Title, req.Content, req.ThumbnailURL, authorID); err != nil {
		logs.NewCustomLog("ARTICLE_DB_010", fmt.Sprintf("failed to create article for user %d: %v", authorID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "create_article_failed",
			Err: err,
		}
	}

	return &article, nil
}


func (r *ArticleRepoImpl) UpdateArticle(articleID, authorID int64, req UpdateArticleRequest) (*Article, *responses.ErrorResponse) {
	var article Article

	query := `WITH updated AS (
			UPDATE tbl_articles
			SET title = $1, content = $2, thumbnail_url = NULLIF($3, ''),
				updated_by = $4, updated_at = NOW()
			WHERE id = $5 AND author_id = $4 AND deleted_at IS NULL
			RETURNING id, title, content, thumbnail_url, author_id, view_count, created_at
		)
		SELECT up.id, up.title, up.content, up.thumbnail_url, up.author_id, up.view_count, up.created_at,
			u.username AS author_username,
			u.first_name AS author_first_name, u.last_name AS author_last_name,
			u.avatar_url AS author_avatar_url,
			COALESCE(lc.like_count, 0) AS like_count,
			COALESCE(cc.comment_count, 0) AS comment_count,
			EXISTS(
				SELECT 1 FROM tbl_article_likes l
				WHERE l.article_id = up.id AND l.user_id = $4 AND l.deleted_at IS NULL
			) AS is_liked
		FROM updated up
		JOIN tbl_users u ON u.id = up.author_id
		LEFT JOIN (
			SELECT article_id, COUNT(*) AS like_count
			FROM tbl_article_likes WHERE deleted_at IS NULL GROUP BY article_id
		) lc ON lc.article_id = up.id
		LEFT JOIN (
			SELECT article_id, COUNT(*) AS comment_count
			FROM tbl_article_comments WHERE deleted_at IS NULL GROUP BY article_id
		) cc ON cc.article_id = up.id`

	if err := r.db_pool.Get(&article, query, req.Title, req.Content, req.ThumbnailURL, authorID, articleID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logs.NewCustomLog("ARTICLE_DB_011", fmt.Sprintf("user %d could not edit article %d: missing or not owner", authorID, articleID), "warn")
			return nil, &responses.ErrorResponse{
				MessageID: "article_not_found_or_not_owner",
				Err: fmt.Errorf("no article updated - either it doesn't exist or you don't own it"),
			}
		}
		logs.NewCustomLog("ARTICLE_DB_012", fmt.Sprintf("failed to update article %d: %v", articleID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "update_article_failed",
			Err: err,
		}
	}

	return &article, nil
}


func (r *ArticleRepoImpl) DeleteArticle(articleID, authorID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_articles
		SET deleted_by = $1, deleted_at = NOW()
		WHERE id = $2 AND author_id = $1 AND deleted_at IS NULL
		RETURNING id`

	var deletedID int64
	if err := r.db_pool.Get(&deletedID, query, authorID, articleID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logs.NewCustomLog("ARTICLE_DB_013", fmt.Sprintf("user %d could not delete article %d: missing or not owner", authorID, articleID), "warn")
			return &responses.ErrorResponse{
				MessageID: "article_not_found_or_not_owner",
				Err: fmt.Errorf("no article deleted - either it doesn't exist or you don't own it"),
			}
		}
		logs.NewCustomLog("ARTICLE_DB_014", fmt.Sprintf("failed to delete article %d: %v", articleID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "delete_article_failed",
			Err: err,
		}
	}

	return nil
}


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
