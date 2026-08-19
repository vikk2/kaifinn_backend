package auth

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type AuthRepo interface {
	CreateUser(req AuthRegisterRequest) (*User, *responses.ErrorResponse)
	GetUserByUsername(username string) (*User, *responses.ErrorResponse)
	UpdateLoginSession(userID int64, loginSession string) *responses.ErrorResponse
	GetLoginSession(userID int64) (string, *responses.ErrorResponse)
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
	
	query := `INSERT INTO tbl_users (first_name, last_name, username, email, password)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING id, first_name, last_name, username, email, password, bio, avatar_url,
			 status_id, created_at, updated_at`

	if err := r.db_pool.Get(&user, query, req.FirstName, req.LastName, req.Username, req.Email, req.Password); err != nil{
		logs.NewCustomLog("USER_DB_003", fmt.Sprintf("failed to insert user %q: %v", req.Username, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "create_user_failed",
			Err: fmt.Errorf("Account already exists"),
		}
	}

	if _, err := r.db_pool.Exec(`UPDATE tbl_users SET created_by = $1 WHERE id = $1`, user.ID); err != nil {
		logs.NewCustomLog("USER_DB_004", fmt.Sprintf("failed to set created_by for user id %v: %v", user.ID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "create_user_failed",
			Err: err,
		}
	}

	return &user, nil
}	

func (r *AuthRepoImpl) GetUserByUsername(username string) (*User, *responses.ErrorResponse){
	var user User

	query := `SELECT id, first_name, last_name, username, email, password, bio, avatar_url,
			status_id, "order", created_by, created_at, updated_by, updated_at, deleted_by, deleted_at
		FROM tbl_users WHERE username = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&user, query, username); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logs.NewCustomLog("USER_DB_001", fmt.Sprintf("no user found for username %q", username), "warn")
		} else {
			logs.NewCustomLog("USER_DB_002", fmt.Sprintf("failed to query user by username: %v", err), "error")
		}
		return nil, &responses.ErrorResponse{
			MessageID: "user_not_found",
			Err: fmt.Errorf("user was not found. Try again"),
		}
	}

	return &user, nil
}
// ជួរ login_session_mobile ដាច់ដោយឡែកពី login_session របស់ web ដូច្នេះ
// ការចូលនៅលើទូរស័ព្ទ មិនធ្វើឲ្យ session នៅលើ web ដាច់ឡើយ
func (r *AuthRepoImpl) UpdateLoginSession(userID int64, loginSession string) *responses.ErrorResponse {
	query := `UPDATE tbl_users SET login_session_mobile = $1, last_login = $2 WHERE id = $3 AND deleted_at IS NULL`

	if _, err := r.db_pool.Exec(query, loginSession, time.Now(), userID); err != nil {
		logs.NewCustomLog("AUTH_DB_001", fmt.Sprintf("failed to update mobile login session for user %d: %v", userID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "session_update_failed",
			Err:       err,
		}
	}

	return nil
}

func (r *AuthRepoImpl) GetLoginSession(userID int64) (string, *responses.ErrorResponse) {
	var loginSession sql.NullString

	query := `SELECT login_session_mobile FROM tbl_users WHERE id = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&loginSession, query, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		logs.NewCustomLog("AUTH_DB_002", fmt.Sprintf("failed to read mobile login session for user %d: %v", userID, err), "error")
		return "", &responses.ErrorResponse{
			MessageID: "session_fetch_failed",
			Err:       err,
		}
	}

	return loginSession.String, nil
}
