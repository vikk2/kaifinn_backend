package posts

import (
	"kaifinn-api/pkg/utils"
	"time"

	"github.com/gofiber/fiber/v3"
)

type Post struct {
	ID           int64      `db:"id" json:"id"`
	UserID       int64      `db:"user_id" json:"user_id"`
	Content      string     `db:"content" json:"content"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    *time.Time `db:"updated_at" json:"updated_at"`
	Images       []string   `db:"-" json:"images"`
	AuthorUsername string   `db:"author_username" json:"author_username"`
	AuthorAvatarURL *string `db:"author_avatar_url" json:"author_avatar_url"`
	LikeCount       int64      `db:"like_count" json:"like_count"`
	CommentCount    int64      `db:"comment_count" json:"comment_count"`
	IsLiked         bool       `db:"is_liked" json:"is_liked"`
}

type CreatePostRequest struct{
	// content or images — at least one is required, but not both
	Content string `json:"content" validate:"required_without=ImageURLs,max=500"`
	ImageURLs []string `json:"image_urls" validate:"required_without=Content,max=10,dive,url"` // max 10 ហើយ dive check detail item នីមួួយៗទៅលើ url
}

type PostResponse struct{
	Post Post `json:"post"`
}

type PostListResponse struct{
	Posts []Post `json:"posts"`
}

func (p *CreatePostRequest) bind(c fiber.Ctx, v *utils.Validator) error{
	if err := c.Bind().Body(p); err != nil {
		return err
	}

	if err := v.Validate(p); err != nil {
		return err
	}
	return nil
}