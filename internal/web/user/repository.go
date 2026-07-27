package user

import (
	// community
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	// internal
	"kaifinn-api/pkg/responses"
)

type UserRepo interface{
	GetUserByID(userID int64) (*UserProfile, *responses.ErrorResponse)
	UpdateProfile(userID int64, req UpdateProfileRequest) (*UserProfile, *responses.ErrorResponse)
	GetPublicUserByID(userID int64) (*UserPublicProfile, *responses.ErrorResponse)
	GetSuggestions(currentUserId int64, limit int) ([]UserPublicProfile, *responses.ErrorResponse)
}

type UserRepoImpl struct{
	db_pool *sqlx.DB
}

func NewUserRepoImpl(db_pool *sqlx.DB) *UserRepoImpl{
	return &UserRepoImpl{
		db_pool: db_pool,
	}
}

func (r *UserRepoImpl) GetUserByID(userID int64) (*UserProfile, *responses.ErrorResponse){
	var userpf UserProfile

	query := `SELECT id, username, email, bio, avatar_url, created_at, updated_at FROM tbl_users WHERE id = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&userpf, query, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows){
			return nil, &responses.ErrorResponse{
				MessageID: "user_not_found",
				Err: err,
			}
		}
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_profile_failed",
			Err: err,
		}
	}

	return &userpf, nil
}

func (r *UserRepoImpl) UpdateProfile(userID int64, req UpdateProfileRequest) (*UserProfile, *responses.ErrorResponse){
	var userpf UserProfile

	query := `UPDATE tbl_users SET username = COALESCE($1, username), bio = COALESCE($2, bio), avatar_url = COALESCE($3, avatar_url), updated_by = $4, updated_at = NOW() WHERE id = $4 AND deleted_at IS NULL RETURNING id, username, email, bio, avatar_url, created_at, updated_at`

	if err := r.db_pool.Get(&userpf, query, req.Username, req.Bio, req.AvatarURL, userID); err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "update_profiled_failed",
			Err: fmt.Errorf("could not update profile — the username may already be taken"),
		}
	}

	return &userpf, nil
}

// សម្រាប់ suggest user ទៅ user ផ្សេងៗទៀត
func (r *UserRepoImpl) GetSuggestions(currentUserId int64, limit int) ([]UserPublicProfile, *responses.ErrorResponse){
	users := []UserPublicProfile{}

	query := `SELECT id, username, bio, avatar_url, created_at
		FROM tbl_users
		WHERE id != $1 AND deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $2`

	if err := r.db_pool.Select(&users, query, currentUserId, limit); err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_suggestions_failed",
			Err: err,
		}
	}

	return users, nil
}

func (r *UserRepoImpl) GetPublicUserByID(userID int64) (*UserPublicProfile, *responses.ErrorResponse){
	var publicUser UserPublicProfile

	query := `SELECT id, username, bio, avatar_url, created_at FROM tbl_users WHERE id = $1 AND deleted_at IS NULL`

	err := r.db_pool.Get(&publicUser, query, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows){
			return nil, &responses.ErrorResponse{
				MessageID: "user_not_found",
				Err: err,
			}
		}
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_public_user_failed",
			Err: err,
		}
	}

	return &publicUser, nil
}
