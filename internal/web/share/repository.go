package share

import (
	"database/sql"
	"errors"
	"fmt"
	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/notify"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type ShareRepo interface {
    AddShare(userID, postID int64, channel string) *responses.ErrorResponse
    CountShares(postID int64) (int64, *responses.ErrorResponse)
    PostExists(postID int64) (bool, *responses.ErrorResponse) // check ថាមាន post ឬអត់ ចៀសវាង post deleted ឬ អត់មាន
    IsSharedToProfile(userID, postID int64) (bool, *responses.ErrorResponse)
    RemoveProfileShare(userID, postID int64) *responses.ErrorResponse
    ListProfileShares(userID, viewerID int64) ([]SharedPost, *responses.ErrorResponse)
    GetImagesForPost(postID int64) ([]string, *responses.ErrorResponse)
}

const ProfileChannel = "profile"

type ShareRepoImpl struct{
	db_pool *sqlx.DB
}

func NewShareRepoImpl(db_pool *sqlx.DB) *ShareRepoImpl{
	return &ShareRepoImpl{
		db_pool: db_pool,
	}
}

func (r *ShareRepoImpl) AddShare(userID, postID int64, channel string) *responses.ErrorResponse {
	query := `INSERT INTO tbl_post_shares (user_id, post_id, channel, created_by) VALUES ($1, $2, $3, $1)`

	if _, err := r.db_pool.Exec(query, userID, postID, channel); err != nil{
		logs.NewCustomLog("SHARE_DB_001", fmt.Sprintf("failed to add share by user %d on post %d: %v", userID, postID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "add_shared_failed",
			Err: err,
		}
	}

	notify.Share(r.db_pool, userID, postID)

	return nil
}

func (r *ShareRepoImpl) CountShares(postID int64) (int64, *responses.ErrorResponse){
	var shareCount int64
	query := `SELECT COUNT(*) FROM tbl_post_shares WHERE post_id = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&shareCount, query, postID); err != nil{
		logs.NewCustomLog("SHARE_DB_002", fmt.Sprintf("failed to count shares for post %d: %v", postID, err), "error")
		return 0, &responses.ErrorResponse{
			MessageID: "count_share_failed",
			Err: err,
		}
	}

	return shareCount, nil
}

func (r *ShareRepoImpl) PostExists(postID int64) (bool, *responses.ErrorResponse){
	var exists int
	query := `SELECT 1 FROM tbl_posts WHERE id = $1 AND deleted_at IS NULL`

	err := r.db_pool.Get(&exists, query, postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows){
			return false, nil
		}
		logs.NewCustomLog("SHARE_DB_003", fmt.Sprintf("failed to check post %d exists: %v", postID, err), "error")
		return false, &responses.ErrorResponse{
			MessageID: "check_post_exists_failed",
			Err: err,
		}
	}

	return true, nil
}

func (r *ShareRepoImpl) IsSharedToProfile(userID, postID int64) (bool, *responses.ErrorResponse){
	var exists int
	query := `SELECT 1 FROM tbl_post_shares
		WHERE user_id = $1 AND post_id = $2 AND channel = $3 AND deleted_at IS NULL`

	err := r.db_pool.Get(&exists, query, userID, postID, ProfileChannel)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows){
			return false, nil
		}
		logs.NewCustomLog("SHARE_DB_004", fmt.Sprintf("failed to check profile share by user %d on post %d: %v", userID, postID, err), "error")
		return false, &responses.ErrorResponse{
			MessageID: "check_profile_share_failed",
			Err: err,
		}
	}

	return true, nil
}

func (r *ShareRepoImpl) RemoveProfileShare(userID, postID int64) *responses.ErrorResponse{
	query := `UPDATE tbl_post_shares SET deleted_by = $1, deleted_at = NOW()
		WHERE user_id = $1 AND post_id = $2 AND channel = $3 AND deleted_at IS NULL`

	if _, err := r.db_pool.Exec(query, userID, postID, ProfileChannel); err != nil {
		logs.NewCustomLog("SHARE_DB_005", fmt.Sprintf("failed to remove profile share by user %d on post %d: %v", userID, postID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "remove_profile_share_failed",
			Err: err,
		}
	}

	return nil
}


func (r *ShareRepoImpl) ListProfileShares(userID, viewerID int64) ([]SharedPost, *responses.ErrorResponse){
	posts := []SharedPost{}

	query := `SELECT
			s.id AS share_id, s.created_at AS shared_at,
			sh.id AS shared_by_id, sh.username AS shared_by_username,
			sh.first_name AS shared_by_first_name, sh.last_name AS shared_by_last_name,
			sh.avatar_url AS shared_by_avatar_url,
			p.id, p.user_id, p.content, p.created_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url,
			u.first_name AS author_first_name, u.last_name AS author_last_name,
			COALESCE(lc.like_count, 0) AS like_count,
			COALESCE(cc.comment_count, 0) AS comment_count,
			COALESCE(sc.share_count, 0) AS share_count,
			EXISTS(
				SELECT 1 FROM tbl_likes l
				WHERE l.post_id = p.id AND l.user_id = $2 AND l.deleted_at IS NULL
			) AS is_liked
		FROM tbl_post_shares s
		JOIN tbl_posts p ON p.id = s.post_id AND p.deleted_at IS NULL
		JOIN tbl_users u ON u.id = p.user_id
		JOIN tbl_users sh ON sh.id = s.user_id
		LEFT JOIN (
			SELECT post_id, COUNT(*) AS like_count
			FROM tbl_likes
			WHERE deleted_at IS NULL
			GROUP BY post_id
		) lc ON lc.post_id = p.id
		LEFT JOIN (
			SELECT post_id, COUNT(*) AS comment_count
			FROM tbl_comments
			WHERE deleted_at IS NULL
			GROUP BY post_id
		) cc ON cc.post_id = p.id
		LEFT JOIN (
			SELECT post_id, COUNT(*) AS share_count
			FROM tbl_post_shares
			WHERE deleted_at IS NULL
			GROUP BY post_id
		) sc ON sc.post_id = p.id
		WHERE s.user_id = $1 AND s.channel = $3 AND s.deleted_at IS NULL
		ORDER BY s.created_at DESC`

	if err := r.db_pool.Select(&posts, query, userID, viewerID, ProfileChannel); err != nil {
		logs.NewCustomLog("SHARE_DB_006", fmt.Sprintf("failed to list profile shares for user %d: %v", userID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "list_profile_shares_failed",
			Err: err,
		}
	}

	return posts, nil
}

// ដដែលនឹង posts.getImagesForPost — កាតត្រូវការរូបរបស់វា ហើយ package
// នេះមិនអាចហៅ method មិន export របស់ package នោះបានទេ
func (r *ShareRepoImpl) GetImagesForPost(postID int64) ([]string, *responses.ErrorResponse){
	var imagesUrl []string
	query := `SELECT image_url FROM tbl_post_images WHERE post_id = $1 ORDER BY "order" ASC`

	if err := r.db_pool.Select(&imagesUrl, query, postID); err != nil {
		logs.NewCustomLog("SHARE_DB_007", fmt.Sprintf("failed to fetch images for post %d: %v", postID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_images_failed",
			Err: err,
		}
	}

	return imagesUrl, nil
}