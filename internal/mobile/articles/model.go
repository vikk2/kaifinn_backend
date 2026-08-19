package articles

import (
	"kaifinn-api/pkg/utils"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Article ជា detail — មាន content ពេញ និង comment របស់វា
type Article struct {
	ID int64 `db:"id" json:"id"`
	Title string `db:"title" json:"title"`
	Content string `db:"content" json:"content"`
	ThumbnailURL *string `db:"thumbnail_url" json:"thumbnail_url"`
	AuthorID int64 `db:"author_id" json:"author_id"`
	AuthorUsername string `db:"author_username" json:"author_username"`
	AuthorFirstName *string `db:"author_first_name" json:"author_first_name"`
	AuthorLastName *string `db:"author_last_name" json:"author_last_name"`
	AuthorAvatarURL *string `db:"author_avatar_url" json:"author_avatar_url"`
	ViewCount int `db:"view_count" json:"view_count"`
	LikeCount int64 `db:"like_count" json:"like_count"`
	CommentCount int64 `db:"comment_count" json:"comment_count"`
	IsLiked bool `db:"is_liked" json:"is_liked"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}


type ArticleSummary struct {
	ID int64 `db:"id" json:"id"`
	Title string `db:"title" json:"title"`
	ThumbnailURL *string `db:"thumbnail_url" json:"thumbnail_url"`
	AuthorID int64 `db:"author_id" json:"author_id"`
	AuthorUsername string `db:"author_username" json:"author_username"`
	AuthorFirstName *string `db:"author_first_name" json:"author_first_name"`
	AuthorLastName *string `db:"author_last_name" json:"author_last_name"`
	AuthorAvatarURL *string `db:"author_avatar_url" json:"author_avatar_url"`
	ViewCount int `db:"view_count" json:"view_count"`
	LikeCount int64 `db:"like_count" json:"like_count"`
	CommentCount int64 `db:"comment_count" json:"comment_count"`
	IsLiked bool `db:"is_liked" json:"is_liked"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type ArticleComment struct {
	ID int64 `db:"id" json:"id"`
	UserID int64 `db:"user_id" json:"user_id"`
	ArticleID int64 `db:"article_id" json:"article_id"`
	Content string `db:"content" json:"content"`
	ParentID *int64 `db:"parent_id" json:"parent_id"`
	AuthorUsername string `db:"author_username" json:"author_username"`
	AuthorAvatarURL *string `db:"author_avatar_url" json:"author_avatar_url"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type CreateArticleCommentRequest struct {
	Content string `json:"content" validate:"required,max=500"`
	ParentID *int64 `json:"parent_id"`
}

func (cr *CreateArticleCommentRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Body(cr); err != nil {
		return err
	}

	if err := v.Validate(cr); err != nil {
		return err
	}
	return nil
}

// like_count ផ្លាស់ប្តូរជាមួយ like ដូច្នេះឆ្លើយវិញទាំងពីរ ដូច post
type ArticleLikeResponse struct {
	Liked bool `json:"liked"`
	LikeCount int64 `json:"like_count"`
}

type ArticleResponse struct {
	Article Article `json:"article"`
}

type ArticleListResponse struct {
	Articles []ArticleSummary `json:"articles"`
}

type ArticleCommentResponse struct {
	Comment ArticleComment `json:"comment"`
}

type ArticleCommentListResponse struct {
	Comments []ArticleComment `json:"comments"`
}
