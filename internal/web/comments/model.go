package comments

import (
	// community package
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"time"
	
	// internal
	"kaifinn-api/pkg/utils"
)

// អ្នកចូលរួមក្នុងការ discussion យកតែ avatar មួយចំនួនដើម្បីបង្ហាញ
type Participant struct{
	UserID int64 `json:"user_id"`
	Username string `json:"username"`
	AvatarURL *string `json:"avatar_url"`
}

type ParticipantList []Participant

func (p *ParticipantList) Scan(src any) error {
	if src == nil {
		*p = nil
		return nil
	}

	var data []byte
	switch v := src.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("unsupported type for participants: %T", src)
	}

	return json.Unmarshal(data, p)
}

type Comment struct{
	ID int64 `json:"id" db:"id"`
	UserID int64 `json:"user_id" db:"user_id"`
	PostID int64 `json:"post_id" db:"post_id"`
	Content string `json:"content" db:"content"`
	ParentID *int64 `json:"parent_id" db:"parent_id"` // nil សម្រាប់ comment ដើម
	ReplyCount int `json:"reply_count" db:"reply_count"` // មានតម្លៃតែពេលទាញ comment ដើម
	Participants ParticipantList `json:"participants" db:"participants"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt *time.Time `json:"updated_at" db:"updated_at"`
	AuthorUsername string `json:"author_username" db:"author_username"`
	AuthorAvatarURL *string `json:"author_avatar_url" db:"author_avatar_url"`
}

type CreateCommentRequest struct{
	Content string `json:"content" validate:"required,max=500"`
	ParentID *int64 `json:"parent_id"`
}

// Only the words. A comment's parent is not editable: moving a reply to another
// thread would rewrite a conversation someone else is already reading.
type UpdateCommentRequest struct{
	Content string `json:"content" validate:"required,max=500"`
}

type CommentResponse struct{
	Comment Comment `json:"comment"`
}

type CommentListResponse struct{
	Comments []Comment `json:"comments"`
}

func (ur *UpdateCommentRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Body(ur); err != nil{
		return err
	}

	if err := v.Validate(ur); err != nil{
		return err
	}
	return nil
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