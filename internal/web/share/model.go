package share

import (
	"kaifinn-api/pkg/utils"
	"time"

	"github.com/gofiber/fiber/v3"
)

type Share struct {
	ID        int64     `db:"id" json:"id"`
	UserID    int64     `db:"user_id" json:"user_id"`
	PostID    int64     `db:"post_id" json:"post_id"`
	Channel   string    `db:"channel" json:"channel"` // copy link, telegram,..
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type CreateShareRequest struct {
	Channel string `json:"channel" validate:"omitempty,max=32"`
}

type ShareResponse struct {
	ShareCount int64 `json:"share_count"`
	URL        string `json:"url"`
	SharedToProfile bool `json:"shared_to_profile"`
}

type SharedPost struct {
	ShareID  int64     `db:"share_id" json:"share_id"`
	SharedAt time.Time `db:"shared_at" json:"shared_at"`
	SharedByID        int64   `db:"shared_by_id" json:"shared_by_id"`
	SharedByUsername  string  `db:"shared_by_username" json:"shared_by_username"`
	SharedByFirstName *string `db:"shared_by_first_name" json:"shared_by_first_name"`
	SharedByLastName  *string `db:"shared_by_last_name" json:"shared_by_last_name"`
	SharedByAvatarURL *string `db:"shared_by_avatar_url" json:"shared_by_avatar_url"`
	ID        int64     `db:"id" json:"id"`
	UserID    int64     `db:"user_id" json:"user_id"`
	Content   string    `db:"content" json:"content"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`  
	Images    []string  `db:"-" json:"images"`
	AuthorUsername  string  `db:"author_username" json:"author_username"`
	AuthorFirstName *string `db:"author_first_name" json:"author_first_name"`
	AuthorLastName  *string `db:"author_last_name" json:"author_last_name"`
	AuthorAvatarURL *string `db:"author_avatar_url" json:"author_avatar_url"`
	LikeCount    int64 `db:"like_count" json:"like_count"`
	CommentCount int64 `db:"comment_count" json:"comment_count"`
	ShareCount   int64 `db:"share_count" json:"share_count"`
	IsLiked      bool  `db:"is_liked" json:"is_liked"`
}

type SharedPostListResponse struct {
	Posts []SharedPost `json:"posts"`
}

func (sr *CreateShareRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Body(sr); err != nil {
		return err
	}

	if err := v.Validate(sr); err != nil {
		return err
	}
	return nil
}
