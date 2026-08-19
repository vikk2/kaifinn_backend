package auth

import (
	// community package
	"github.com/gofiber/fiber/v3"
	"time"

	// internal
	"kaifinn-api/pkg/utils"
)

type User struct{
	ID int64 `db:"id"`
	Username string `db:"username"`
	FirstName *string `db:"first_name"`
	LastName *string `db:"last_name"`
	Email string `db:"email"`
	Password string `db:"password"`
	Bio *string `db:"bio"`
	AvatarURL *string `db:"avatar_url"`
	StatusID int16 `db:"status_id" json:"status_id"`
	Order *int `db:"order"`
	CreatedBy *int `db:"created_by"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedBy *int       `db:"updated_by"`
	UpdatedAt *time.Time `db:"updated_at"`
	DeletedBy *int       `db:"deleted_by"`
	DeletedAt *time.Time `db:"deleted_at"`
}

type AuthLoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type AuthRegisterRequest struct {
	FirstName string `json:"first_name" validate:"required,max=70"`
	LastName string `json:"last_name" validate:"required,max=70"`
	Username string `json:"username" validate:"required"`
	Email string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type AuthResponse struct {
	Auth Auth `json:"auth"`
}

type Auth struct{
	Token string `json:"token"`
	TokenType string `json:"token_type"`
}

func (al *AuthLoginRequest) bind(c fiber.Ctx, v *utils.Validator) error{
	if err := c.Bind().Body(al); err != nil {
		return err
	}

	if err := v.Validate(al); err != nil {
		return err
	}

	return nil
}

func (ar *AuthRegisterRequest) bind(c fiber.Ctx, v *utils.Validator) error{
	if err := c.Bind().Body(ar); err != nil {
		return err
	}

	if err := v.Validate(ar); err != nil {
		return err
	}

	return nil
}
