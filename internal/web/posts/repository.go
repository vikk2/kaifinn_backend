package posts

import (
	"database/sql"
	"errors"
	"fmt"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type PostRepo interface {
	CreatePost(userID int64, req CreatePostRequest) (*Post, *responses.ErrorResponse)
	GetFeed(currentUserId int64) ([]Post, *responses.ErrorResponse)
	GetPostsByUser(authorID int64, currentUserId int64) ([]Post, *responses.ErrorResponse)
	GetPostByID(postID int64, currentUserId int64) (*Post, *responses.ErrorResponse)
	DeletePost(postID int64, userID int64) *responses.ErrorResponse
}

type PostRepoImpl struct {
	db_pool *sqlx.DB
}

func NewPostRepoImpl(db_pool *sqlx.DB) *PostRepoImpl {
	return &PostRepoImpl{
		db_pool: db_pool,
	}
}

func (p *PostRepoImpl) CreatePost(userID int64, req CreatePostRequest) (*Post, *responses.ErrorResponse) {
	var post Post

	// join the author back on so a created post has the same shape as a feed row —
	// without it the client renders an empty username and the default avatar
	query := `WITH inserted AS (
			INSERT INTO tbl_posts (user_id, content, created_by)
			VALUES ($1, $2, $3)
			RETURNING id, user_id, content, created_at, updated_at
		)
		SELECT
			i.id, i.user_id, i.content, i.created_at, i.updated_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url,
			0::bigint AS like_count,
			0::bigint AS comment_count,
			false AS is_liked
		FROM inserted i
		JOIN tbl_users u ON u.id = i.user_id`

	if err := p.db_pool.Get(&post, query, userID, req.Content, userID); err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "upload_post_failed",
			Err:       err,
		}
	}

	// add រូបចូលទៅក្នុង tbl_post_images ម្ដងមួយ
	for i, url := range req.ImageURLs {
		imgQuery := `INSERT INTO tbl_post_images (post_id, image_url, "order") VALUES ($1, $2, $3)`

		if _, err := p.db_pool.Exec(imgQuery, post.ID, url, i); err != nil {
			return nil, &responses.ErrorResponse{
				MessageID: "attach_images_failed",
				Err:       err,
			}
		}
	}

	post.Images = req.ImageURLs
	return &post, nil
}

func (p *PostRepoImpl) GetFeed(currentUserId int64) ([]Post, *responses.ErrorResponse) {
	// non-nil so an empty feed serialises to [] instead of null
	posts := []Post{}

	query := `SELECT 
			p.id, p.user_id, p.content, p.created_at, p.updated_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url,
			COALESCE(lc.like_count, 0) AS like_count,
			COALESCE(cc.comment_count, 0) AS comment_count,
			EXISTS(
				SELECT 1 FROM tbl_likes l
				WHERE l.post_id = p.id AND l.user_id = $1 AND l.deleted_at IS NULL
			) AS is_liked
		FROM tbl_posts p
		JOIN tbl_users u ON u.id = p.user_id
		LEFT JOIN (
			SELECT post_id, COUNT(*) AS like_count
			FROM tbl_likes
			WHERE deleted_at IS NULL
			GROUP BY post_id
		) lc ON lc.post_id = p.id
		LEFT JOIN (
			SELECT post_id, COUNT(*) AS comment_count
			FROM tbl_comments
			WHERE deleted_at IS NULL
			GROUP BY post_id
		) cc ON cc.post_id = p.id
		WHERE p.deleted_at IS NULL
		ORDER BY p.created_at DESC`

	if err := p.db_pool.Select(&posts, query, currentUserId); err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_feed_failed",
			Err:       err,
		}
	}

	// ភ្ជាប់រូបទៅនឹង post
	for i := range posts {
		images, err := p.getImagesForPost(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Images = images
	}

	return posts, nil
}

// ដូច GetFeed ប៉ុន្តែ filter តាម author សម្រាប់ profile page
func (p *PostRepoImpl) GetPostsByUser(authorID int64, currentUserId int64) ([]Post, *responses.ErrorResponse) {
	// non-nil so an author with no posts serialises to [] instead of null
	posts := []Post{}

	query := `SELECT
			p.id, p.user_id, p.content, p.created_at, p.updated_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url,
			COALESCE(lc.like_count, 0) AS like_count,
			COALESCE(cc.comment_count, 0) AS comment_count,
			EXISTS(
				SELECT 1 FROM tbl_likes l
				WHERE l.post_id = p.id AND l.user_id = $2 AND l.deleted_at IS NULL
			) AS is_liked
		FROM tbl_posts p
		JOIN tbl_users u ON u.id = p.user_id
		LEFT JOIN (
			SELECT post_id, COUNT(*) AS like_count
			FROM tbl_likes
			WHERE deleted_at IS NULL
			GROUP BY post_id
		) lc ON lc.post_id = p.id
		LEFT JOIN (
			SELECT post_id, COUNT(*) AS comment_count
			FROM tbl_comments
			WHERE deleted_at IS NULL
			GROUP BY post_id
		) cc ON cc.post_id = p.id
		WHERE p.user_id = $1 AND p.deleted_at IS NULL
		ORDER BY p.created_at DESC`

	if err := p.db_pool.Select(&posts, query, authorID, currentUserId); err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_user_posts_failed",
			Err:       err,
		}
	}

	// ភ្ជាប់រូបទៅនឹង post
	for i := range posts {
		images, err := p.getImagesForPost(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Images = images
	}

	return posts, nil
}

func (p *PostRepoImpl) GetPostByID(postID int64, currentUserId int64) (*Post, *responses.ErrorResponse) {
	var post Post

	query := `SELECT
			p.id, p.user_id, p.content, p.created_at, p.updated_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url,
			COALESCE(lc.like_count, 0) AS like_count,
			COALESCE(cc.comment_count, 0) AS comment_count,
			EXISTS(
				SELECT 1 FROM tbl_likes l
				WHERE l.post_id = p.id AND l.user_id = $2 AND l.deleted_at IS NULL
			) AS is_liked
		FROM tbl_posts p
		JOIN tbl_users u ON u.id = p.user_id
		LEFT JOIN (
			SELECT post_id, COUNT(*) AS like_count
			FROM tbl_likes
			WHERE deleted_at IS NULL
			GROUP BY post_id
		) lc ON lc.post_id = p.id
		LEFT JOIN (
			SELECT post_id, COUNT(*) AS comment_count
			FROM tbl_comments
			WHERE deleted_at IS NULL
			GROUP BY post_id
		) cc ON cc.post_id = p.id
		WHERE p.id = $1 AND p.deleted_at IS NULL`

	if err := p.db_pool.Get(&post, query, postID, currentUserId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &responses.ErrorResponse{
				MessageID: "post_not_found",
				Err:       err,
			}
		}
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_post_failed",
			Err:       err,
		}
	}

	images, err := p.getImagesForPost(post.ID)
	if err != nil {
		return nil, err
	}
	post.Images = images

	return &post, nil
}

func (p *PostRepoImpl) DeletePost(postID int64, userID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_posts SET deleted_by = $1, deleted_at = NOW() WHERE id = $2 AND user_id = $1 AND deleted_at IS NULL RETURNING id`

	var deletedID int64
	err := p.db_pool.Get(&deletedID, query, userID, postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &responses.ErrorResponse{
				MessageID: "post_not_found_or_not_owner",
				Err:       fmt.Errorf("no post deleted - either it doesn't exist or you don't own it"),
			}
		}
		return &responses.ErrorResponse{
			MessageID: "delete_post_failed",
			Err:       err,
		}
	}

	return nil
}

func (p *PostRepoImpl) getImagesForPost(postID int64) ([]string, *responses.ErrorResponse) {
	var imagesUrl []string
	query := `SELECT image_url FROM tbl_post_images WHERE post_id = $1 ORDER BY "order" ASC`

	if err := p.db_pool.Select(&imagesUrl, query, postID); err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_images_failed",
			Err:       err,
		}
	}

	return imagesUrl, nil
}
