package user

import (
	// community
	"time"
	"github.com/gofiber/fiber/v3"
	
	// internal
	"kaifinn-api/pkg/utils"
)

type UserProfile struct{ // សម្រាប់ profile ផ្ទាល់ខ្លួន
	ID int64 `db:"id" json:"id"`
	FirstName *string `db:"first_name" json:"first_name"`
	LastName *string `db:"last_name" json:"last_name"`
	Username string `db:"username" json:"username"`
	Email string `db:"email" json:"email"`
	Bio *string `db:"bio" json:"bio"`
	AvatarURL *string `db:"avatar_url" json:"avatar_url"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    *time.Time `db:"updated_at" json:"updated_at"`
}

type UserPublicProfile struct { // profile អ្នកផ្សេង
	ID        int64      `db:"id" json:"id"`
	// អាចទទេ គណនីដែលបង្កើតមុនពេលមានឈ្មោះពិត នៅតែបង្ហាញតែ username
	FirstName *string    `db:"first_name" json:"first_name"`
	LastName  *string    `db:"last_name" json:"last_name"`
	Username  string     `db:"username" json:"username"`
	Bio       *string    `db:"bio" json:"bio"`
	AvatarURL *string    `db:"avatar_url" json:"avatar_url"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
}

type PublicProfileResponse struct { // response profile អ្នកផ្សេង
	User UserPublicProfile `json:"user"`
}

type UserListResponse struct { // response បញ្ជី user សម្រាប់ suggestions
	Users []UserPublicProfile `json:"users"`
}

type UpdateProfileRequest struct{ // request update profile
	FirstName *string `json:"first_name" validate:"omitempty,max=70"`
	LastName *string `json:"last_name" validate:"omitempty,max=70"`
	Username *string `json:"username" validate:"omitempty,min=3,max=30"`
	Bio *string `json:"bio" validate:"omitempty,max=160"`
	AvatarURL *string `json:"avatar_url" validate:"omitempty,url"`
}

type ProfileResponse struct{ //response profile 
	User UserProfile `json:"user"`
}

func (u *UpdateProfileRequest) bind(c fiber.Ctx, v *utils.Validator) error { // validation ទី 1
	if err := c.Bind().Body(u); err != nil {
		return err
	}

	if err := v.Validate(u); err != nil {
		return err
	}

	return nil
}