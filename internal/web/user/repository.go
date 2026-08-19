package user

import (
	// community
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	// internal
	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/responses"
)

type UserRepo interface{
	GetUserByID(userID int64) (*UserProfile, *responses.ErrorResponse)
	UpdateProfile(userID int64, req UpdateProfileRequest) (*UserProfile, *responses.ErrorResponse)
	GetPublicUserByID(userID int64) (*UserPublicProfile, *responses.ErrorResponse)
	GetPublicUserByUsername(username string) (*UserPublicProfile, *responses.ErrorResponse)
	SearchUsers(query string, limit int) ([]UserPublicProfile, *responses.ErrorResponse)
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

	query := `SELECT id, first_name, last_name, username, email, bio, avatar_url, created_at, updated_at FROM tbl_users WHERE id = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&userpf, query, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows){
			logs.NewCustomLog("USER_DB_005", fmt.Sprintf("profile for user %d not found", userID), "warn")
			return nil, &responses.ErrorResponse{
				MessageID: "user_not_found",
				Err: err,
			}
		}
		logs.NewCustomLog("USER_DB_006", fmt.Sprintf("failed to fetch profile for user %d: %v", userID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_profile_failed",
			Err: err,
		}
	}

	return &userpf, nil
}

func (r *UserRepoImpl) UpdateProfile(userID int64, req UpdateProfileRequest) (*UserProfile, *responses.ErrorResponse){
	var userpf UserProfile

	query := `UPDATE tbl_users SET
			first_name = COALESCE($1, first_name),
			last_name = COALESCE($2, last_name),
			username = COALESCE($3, username),
			bio = COALESCE($4, bio),
			avatar_url = COALESCE($5, avatar_url),
			updated_by = $6, updated_at = NOW()
		WHERE id = $6 AND deleted_at IS NULL
		RETURNING id, first_name, last_name, username, email, bio, avatar_url, created_at, updated_at`

	if err := r.db_pool.Get(&userpf, query, req.FirstName, req.LastName, req.Username, req.Bio, req.AvatarURL, userID); err != nil {
		logs.NewCustomLog("USER_DB_007", fmt.Sprintf("failed to update profile for user %d: %v", userID, err), "error")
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

	// មនុស្សដែលអ្នកតាមដានរួចហើយ មិនមែនជាការណែនាំទៀតទេ — គេនៅតែបង្ហាញ
	// នៅទីនេះ ដែលធ្វើឲ្យបញ្ជីនេះស្នើឲ្យធ្វើអ្វីដែលអ្នកបានធ្វើរួច
	query := `SELECT u.id, u.first_name, u.last_name, u.username, u.bio, u.avatar_url, u.created_at
		FROM tbl_users u
		WHERE u.id != $1 AND u.deleted_at IS NULL
		AND NOT EXISTS (
			SELECT 1 FROM tbl_follows f
			WHERE f.follower_id = $1 AND f.following_id = u.id AND f.deleted_at IS NULL
		)
		ORDER BY u.created_at DESC
		LIMIT $2`

	if err := r.db_pool.Select(&users, query, currentUserId, limit); err != nil {
		logs.NewCustomLog("USER_DB_010", fmt.Sprintf("failed to fetch suggestions for user %d: %v", currentUserId, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_suggestions_failed",
			Err: err,
		}
	}

	return users, nil
}

func (r *UserRepoImpl) GetPublicUserByID(userID int64) (*UserPublicProfile, *responses.ErrorResponse){
	var publicUser UserPublicProfile

	query := `SELECT id, first_name, last_name, username, bio, avatar_url, created_at FROM tbl_users WHERE id = $1 AND deleted_at IS NULL`

	err := r.db_pool.Get(&publicUser, query, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows){
			logs.NewCustomLog("USER_DB_008", fmt.Sprintf("public profile for user %d not found", userID), "warn")
			return nil, &responses.ErrorResponse{
				MessageID: "user_not_found",
				Err: err,
			}
		}
		logs.NewCustomLog("USER_DB_009", fmt.Sprintf("failed to fetch public profile for user %d: %v", userID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_public_user_failed",
			Err: err,
		}
	}

	return &publicUser, nil
}

// The same public profile, found by name instead of id — what an @mention has
// to go on. Case-insensitive, because a mention is typed by a person, not
// picked from a list.
func (r *UserRepoImpl) GetPublicUserByUsername(username string) (*UserPublicProfile, *responses.ErrorResponse) {
	var publicUser UserPublicProfile

	query := `SELECT id, first_name, last_name, username, bio, avatar_url, created_at
		FROM tbl_users WHERE LOWER(username) = LOWER($1) AND deleted_at IS NULL`

	if err := r.db_pool.Get(&publicUser, query, username); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &responses.ErrorResponse{
				MessageID: "user_not_found",
				Err:       err,
			}
		}
		logs.NewCustomLog("USER_DB_010", fmt.Sprintf("failed to fetch profile for %q: %v", username, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_public_user_failed",
			Err:       err,
		}
	}

	return &publicUser, nil
}

// People matching what has been typed so far — for the @mention picker, and
// for any search that grows later.
//
// Ordered so a prefix beats a mid-word hit: typing "vi" should offer "visal"
// before "davis". ILIKE rather than LOWER(...) LIKE so the pattern reads as
// what it is; the lists are small enough that an index scan is not the point.
func (r *UserRepoImpl) SearchUsers(query string, limit int) ([]UserPublicProfile, *responses.ErrorResponse) {
	users := []UserPublicProfile{}

	sql := `SELECT id, first_name, last_name, username, bio, avatar_url, created_at
		FROM tbl_users
		WHERE deleted_at IS NULL
		  AND (username ILIKE $1 || '%'
		       OR username ILIKE '%' || $1 || '%'
		       OR first_name ILIKE $1 || '%'
		       OR last_name ILIKE $1 || '%')
		ORDER BY (username ILIKE $1 || '%') DESC, username ASC
		LIMIT $2`

	if err := r.db_pool.Select(&users, sql, query, limit); err != nil {
		logs.NewCustomLog("USER_DB_011", fmt.Sprintf("failed to search users for %q: %v", query, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "search_users_failed",
			Err:       err,
		}
	}

	return users, nil
}
