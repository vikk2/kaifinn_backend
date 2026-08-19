package comments

import (
	"kaifinn-api/pkg/utils"
	"time"

	"github.com/gofiber/fiber/v3"
)

type Comment struct{
	ID int64 `json:"id" db:"id"`
	UserID int64 `json:"user_id" db:"user_id"`
	PostID int64 `json:"post_id" db:"post_id"`
	Content string `json:"content" db:"content"`
	ParentID *int64 `json:"parent_id" db:"parent_id"` // nil សម្រាប់ comment ដើម
	ReplyCount int `json:"reply_count" db:"reply_count"` // មានតម្លៃតែពេលទាញ comment ដើម
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt *time.Time `json:"updated_at" db:"updated_at"`
	AuthorUsername string `json:"author_username" db:"author_username"`
	AuthorAvatarURL *string `json:"author_avatar_url" db:"author_avatar_url"`
}

type CreateCommentRequest struct{
	Content string `json:"content" validate:"required,max=500"`
	ParentID *int64 `json:"parent_id"`
}

type CommentResponse struct{
	Comment Comment `json:"comment"`
}

type CommentListResponse struct{
	Comments []Comment `json:"comments"`
}

func (cr *CreateCommentRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Body(cr); err != nil{
		return err
	}

	if err := v.Validate(cr); err != nil{
		return err
	}
	return nil
}