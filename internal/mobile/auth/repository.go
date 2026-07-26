package auth

import (
	"fmt"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type AuthRepo interface {
	CreateUser(req AuthRegisterRequest) (*User, *responses.ErrorResponse)
	GetUserByUsername(username string) (*User, *responses.ErrorResponse)
}

type AuthRepoImpl struct{
	db_pool *sqlx.DB
}

func NewAuthRepoImpl(db_pool *sqlx.DB) *AuthRepoImpl{
	return &AuthRepoImpl{
		db_pool: db_pool,
	}
}

func (r *AuthRepoImpl) CreateUser(req AuthRegisterRequest) (*User, *responses.ErrorResponse){
	var user User
	
	query := `INSERT INTO tbl_users (username, email, password) VALUES ($1, $2, $3)
			 RETURNING id, username, email, password, bio, avatar_url, status_id, created_at, updated_at`

	if err := r.db_pool.Get(&user, query, req.Username, req.Email, req.Password); err != nil{
		return nil, &responses.ErrorResponse{
			MessageID: "create_user_failed",
			Err: fmt.Errorf("Account already exists"),
		}
	}

	if _, err := r.db_pool.Exec(`UPDATE tbl_users SET created_by = $1 WHERE id = $1`, user.ID); err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "create_user_failed",
			Err: err,
		}
	}

	return &user, nil
}	

func (r *AuthRepoImpl) GetUserByUsername(username string) (*User, *responses.ErrorResponse){
	var user User

	query := `SELECT * FROM tbl_users WHERE username = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&user, query, username); err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "user_not_found",
			Err: fmt.Errorf("user was not found. Try again"),
		}
	}

	return &user, nil
}