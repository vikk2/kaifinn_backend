package posts

import (
	"database/sql"
	"errors"
	"fmt"
	"kaifinn-api/pkg/hashtag"
	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/notify"
	"kaifinn-api/pkg/paging"
	"kaifinn-api/pkg/responses"
	"kaifinn-api/pkg/unfurl"
	"strings"

	"github.com/jmoiron/sqlx"
)

type PostRepo interface {
	CreatePost(userID int64, req CreatePostRequest) (*Post, *responses.ErrorResponse)
	GetFeed(currentUserId int64, tag string, limit int, cursor *paging.Cursor) ([]Post, *responses.ErrorResponse)
	GetFollowingFeed(currentUserId int64, tag string, limit int, cursor *paging.Cursor) ([]Post, *responses.ErrorResponse)
	TrendingTags(limit int) ([]TagCount, *responses.ErrorResponse)
	GetPostsByUser(authorID int64, currentUserId int64, limit int, cursor *paging.Cursor) ([]Post, *responses.ErrorResponse)
	GetPostByID(postID int64, currentUserId int64) (*Post, *responses.ErrorResponse)
	UpdatePost(postID int64, userID int64, req UpdatePostRequest) (*Post, *responses.ErrorResponse)
	DeletePost(postID int64, userID int64) *responses.ErrorResponse
	SearchLocations(query string, limit int) ([]LocationSuggestion, *responses.ErrorResponse)
}

type PostRepoImpl struct {
	db_pool *sqlx.DB
}

func NewPostRepoImpl(db_pool *sqlx.DB) *PostRepoImpl {
	return &PostRepoImpl{
		db_pool: db_pool,
	}
}

func (p *PostRepoImpl) CreatePost(userID int64, req CreatePostRequest) (*Post, *responses.ErrorResponse) {
	var post Post

	query := `WITH inserted AS (
			INSERT INTO tbl_posts (user_id, content, location, created_by)
			VALUES ($1, $2, $3, $4)
			RETURNING id, user_id, content, location, created_at, updated_at
		)
		SELECT
			i.id, i.user_id, i.content, i.location, i.created_at, i.updated_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url,
			u.first_name AS author_first_name, u.last_name AS author_last_name,
			0::bigint AS like_count,
			0::bigint AS comment_count,
			0::bigint AS share_count,
			false AS is_liked,
			-- your own post, and nobody follows themselves
			false AS is_following_author,
			false AS author_follows_you
		FROM inserted i
		JOIN tbl_users u ON u.id = i.user_id`

	// nilIfEmpty so an unnamed place stores NULL rather than '' — the column is
	// nullable precisely so the two cannot both mean "no location".
	if err := p.db_pool.Get(&post, query, userID, req.Content, nilIfEmpty(strings.TrimSpace(req.Location)), userID); err != nil {
		logs.NewCustomLog("POST_DB_001", fmt.Sprintf("failed to insert post for user %d: %v", userID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "upload_post_failed",
			Err:       err,
		}
	}

	// add រូបចូលទៅក្នុង tbl_post_images ម្ដងមួយ
	for i, url := range req.ImageURLs {
		imgQuery := `INSERT INTO tbl_post_images (post_id, image_url, "order") VALUES ($1, $2, $3)`

		if _, err := p.db_pool.Exec(imgQuery, post.ID, url, i); err != nil {
			logs.NewCustomLog("POST_DB_002", fmt.Sprintf("failed to attach image %d to post %d: %v", i, post.ID, err), "error")
			return nil, &responses.ErrorResponse{
				MessageID: "attach_images_failed",
				Err:       err,
			}
		}
	}

	post.Images = req.ImageURLs

	p.syncHashtags(post.ID, req.Content)

	notify.Mentions(p.db_pool, userID, post.ID, req.Content, 0, excerptOf(req.Content),
		"mentioned you in a post", true)

	if req.LinkURL != "" {
		post.Link = p.attachLink(post.ID, userID, req.LinkURL)
	}

	return &post, nil
}


func (p *PostRepoImpl) UpdatePost(postID int64, userID int64, req UpdatePostRequest) (*Post, *responses.ErrorResponse) {
	content := strings.TrimSpace(req.Content)

	if content == "" {
		images, err := p.getImagesForPost(postID)
		if err != nil {
			return nil, err
		}
		if len(images) == 0 {
			return nil, &responses.ErrorResponse{
				MessageID: "post_would_be_empty",
				Err:       errors.New("a post with no attachments cannot have empty content"),
			}
		}
	}

	query := `UPDATE tbl_posts
		SET content = $1, location = $4, updated_at = CURRENT_TIMESTAMP, updated_by = $2
		WHERE id = $3 AND user_id = $2 AND deleted_at IS NULL`

	result, err := p.db_pool.Exec(query, content, userID, postID,
		nilIfEmpty(strings.TrimSpace(req.Location)))
	if err != nil {
		logs.NewCustomLog("POST_DB_012", fmt.Sprintf("failed to update post %d: %v", postID, err), "error")
		return nil, &responses.ErrorResponse{MessageID: "update_post_failed", Err: err}
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return nil, &responses.ErrorResponse{
			MessageID: "post_not_found",
			Err:       errors.New("no post with that id belongs to this user"),
		}
	}

	p.syncHashtags(postID, content)

	notify.Mentions(p.db_pool, userID, postID, content, 0, excerptOf(content),
		"mentioned you in a post", true)

	p.syncLink(postID, userID, req.LinkURL)


	return p.GetPostByID(postID, userID)
}


// The post's tags, rewritten from its text.
//
// Delete-then-insert rather than a diff: these rows are derived from content, a
// post carries a handful of tags at most, and an edit that changes the text
// usually changes several of them at once. Reconciling would be more code for
// no less work.
//
// Failures are logged, not returned. A tag row is an index into the post, not
// part of it — losing one must not fail the write that carried the words, the
// same way a link that will not unfurl still leaves the post standing.
func (p *PostRepoImpl) syncHashtags(postID int64, content string) {
	if _, err := p.db_pool.Exec(`DELETE FROM tbl_post_hashtags WHERE post_id = $1`, postID); err != nil {
		logs.NewCustomLog("POST_DB_015", fmt.Sprintf("failed to clear hashtags on post %d: %v", postID, err), "error")
		return
	}

	for _, tag := range hashtag.Extract(content) {
		if _, err := p.db_pool.Exec(
			`INSERT INTO tbl_post_hashtags (post_id, tag) VALUES ($1, $2)
			 ON CONFLICT (post_id, tag) DO NOTHING`, postID, tag); err != nil {
			logs.NewCustomLog("POST_DB_016", fmt.Sprintf("failed to attach tag %q to post %d: %v", tag, postID, err), "error")
		}
	}
}

func (p *PostRepoImpl) syncLink(postID int64, userID int64, rawURL string) {
	existing := p.getLinkForPost(postID)

	if rawURL == "" {
		if existing != nil {
			p.dropLink(postID, userID)
		}
		return
	}

	if existing != nil && (existing.URL == rawURL) {
		return
	}

	if existing != nil {
		p.dropLink(postID, userID)
	}
	p.attachLink(postID, userID, rawURL)
}


func (p *PostRepoImpl) dropLink(postID int64, userID int64) {
	query := `UPDATE tbl_post_links
		SET deleted_at = CURRENT_TIMESTAMP, deleted_by = $2
		WHERE post_id = $1 AND deleted_at IS NULL`

	if _, err := p.db_pool.Exec(query, postID, userID); err != nil {
		logs.NewCustomLog("POST_DB_013", fmt.Sprintf("failed to drop link on post %d: %v", postID, err), "error")
	}
}


func (p *PostRepoImpl) attachLink(postID int64, userID int64, rawURL string) *PostLink {
	link := &PostLink{URL: rawURL}

	if preview, err := unfurl.Fetch(rawURL); err != nil {
		logs.NewCustomLog("POST_DB_009", fmt.Sprintf("could not unfurl %q for post %d: %v", rawURL, postID, err), "info")
	} else {
		link.URL = preview.URL
		link.Title = nilIfEmpty(preview.Title)
		link.Description = nilIfEmpty(preview.Description)
		link.ImageURL = nilIfEmpty(preview.ImageURL)
		link.SiteName = nilIfEmpty(preview.SiteName)
	}

	query := `INSERT INTO tbl_post_links (post_id, url, title, description, image_url, site_name, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	if _, err := p.db_pool.Exec(query, postID, link.URL, link.Title, link.Description,
		link.ImageURL, link.SiteName, userID); err != nil {
		logs.NewCustomLog("POST_DB_010", fmt.Sprintf("failed to attach link to post %d: %v", postID, err), "error")
		return nil
	}

	return link
}


// LIKE reads %, _ and \ as syntax. A place typed with one of them would
// otherwise match far more than it should, so they are escaped back into
// literals before the pattern is built.
var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

// Places already used in posts, matching what has been typed so far.
//
// Ranked with prefix matches first, then by how often each place is used: typing
// "ph" should lead with "Phnom Penh" rather than somewhere that merely contains
// those letters. Substring matching is kept as well, so "penh" still finds it.
//
// An empty query returns the most-used places overall, which is what the picker
// shows before anything is typed.
func (p *PostRepoImpl) SearchLocations(query string, limit int) ([]LocationSuggestion, *responses.ErrorResponse) {
	// non-nil so an empty result serialises to [] instead of null
	out := []LocationSuggestion{}
	term := likeEscaper.Replace(strings.TrimSpace(query))

	sqlQuery := `SELECT location AS name, COUNT(*) AS uses
		FROM tbl_posts
		WHERE deleted_at IS NULL
		  AND location IS NOT NULL
		  AND location <> ''
		  AND ($1 = '' OR location ILIKE '%' || $1 || '%')
		GROUP BY location
		ORDER BY (lower(location) LIKE lower($1) || '%') DESC, COUNT(*) DESC, location ASC
		LIMIT $2`

	if err := p.db_pool.Select(&out, sqlQuery, term, limit); err != nil {
		logs.NewCustomLog("POST_DB_014", fmt.Sprintf("failed to search locations for %q: %v", query, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_locations_failed",
			Err:       err,
		}
	}

	return out, nil
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}


func (p *PostRepoImpl) getLinkForPost(postID int64) *PostLink {
	var link PostLink
	query := `SELECT url, title, description, image_url, site_name
		FROM tbl_post_links WHERE post_id = $1 AND deleted_at IS NULL`

	if err := p.db_pool.Get(&link, query, postID); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			logs.NewCustomLog("POST_DB_011", fmt.Sprintf("failed to fetch link for post %d: %v", postID, err), "error")
		}
		return nil
	}

	return &link
}

func (p *PostRepoImpl) GetPostByID(postID int64, currentUserId int64) (*Post, *responses.ErrorResponse) {
	var post Post

	query := `SELECT
			p.id, p.user_id, p.content, p.location, p.created_at, p.updated_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url,
			u.first_name AS author_first_name, u.last_name AS author_last_name,
			COALESCE(lc.like_count, 0) AS like_count,
			COALESCE(cc.comment_count, 0) AS comment_count,
			COALESCE(sc.share_count, 0) AS share_count,
			EXISTS(
				SELECT 1 FROM tbl_likes l
				WHERE l.post_id = p.id AND l.user_id = $2 AND l.deleted_at IS NULL
			) AS is_liked,
			EXISTS(
				SELECT 1 FROM tbl_follows f
				WHERE f.follower_id = $2 AND f.following_id = p.user_id AND f.deleted_at IS NULL
			) AS is_following_author,
			EXISTS(
				SELECT 1 FROM tbl_follows f
				WHERE f.follower_id = p.user_id AND f.following_id = $2 AND f.deleted_at IS NULL
			) AS author_follows_you
		FROM tbl_posts p
		JOIN tbl_users u ON u.id = p.user_id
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
		WHERE p.id = $1 AND p.deleted_at IS NULL`

	if err := p.db_pool.Get(&post, query, postID, currentUserId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logs.NewCustomLog("POST_DB_004", fmt.Sprintf("post %d not found", postID), "warn")
			return nil, &responses.ErrorResponse{
				MessageID: "post_not_found",
				Err:       err,
			}
		}
		logs.NewCustomLog("POST_DB_005", fmt.Sprintf("failed to fetch post %d: %v", postID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_post_failed",
			Err:       err,
		}
	}

	images, err := p.getImagesForPost(post.ID)
	if err != nil {
		return nil, err
	}
	post.Images = images
	post.Link = p.getLinkForPost(post.ID)

	return &post, nil
}


func (p *PostRepoImpl) DeletePost(postID int64, userID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_posts SET deleted_by = $1, deleted_at = NOW() WHERE id = $2 AND user_id = $1 AND deleted_at IS NULL RETURNING id`

	var deletedID int64
	err := p.db_pool.Get(&deletedID, query, userID, postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logs.NewCustomLog("POST_DB_006", fmt.Sprintf("user %d could not delete post %d: missing or not owner", userID, postID), "warn")
			return &responses.ErrorResponse{
				MessageID: "post_not_found_or_not_owner",
				Err:       fmt.Errorf("no post deleted - either it doesn't exist or you don't own it"),
			}
		}
		logs.NewCustomLog("POST_DB_007", fmt.Sprintf("failed to delete post %d for user %d: %v", postID, userID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "delete_post_failed",
			Err:       err,
		}
	}

	return nil
}

const feedRowSelect = `SELECT
			p.id, p.user_id, p.content, p.location, p.created_at, p.updated_at,
			u.username AS author_username, u.avatar_url AS author_avatar_url,
			u.first_name AS author_first_name, u.last_name AS author_last_name,
			COALESCE(lc.like_count, 0) AS like_count,
			COALESCE(cc.comment_count, 0) AS comment_count,
			COALESCE(sc.share_count, 0) AS share_count,
			EXISTS(
				SELECT 1 FROM tbl_likes l
				WHERE l.post_id = p.id AND l.user_id = $1 AND l.deleted_at IS NULL
			) AS is_liked,
			EXISTS(
				SELECT 1 FROM tbl_follows f
				WHERE f.follower_id = $1 AND f.following_id = p.user_id AND f.deleted_at IS NULL
			) AS is_following_author,
			EXISTS(
				SELECT 1 FROM tbl_follows f
				WHERE f.follower_id = p.user_id AND f.following_id = $1 AND f.deleted_at IS NULL
			) AS author_follows_you
		FROM tbl_posts p
		JOIN tbl_users u ON u.id = p.user_id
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
		WHERE p.deleted_at IS NULL`


func pagedQuery(where string, args []any, limit int, cursor *paging.Cursor) (string, []any) {
	query := feedRowSelect + where

	if cursor != nil {
		query += fmt.Sprintf(" AND (p.created_at, p.id) < ($%d, $%d)", len(args)+1, len(args)+2)
		args = append(args, cursor.CreatedAt, cursor.ID)
	}

	query += fmt.Sprintf(" ORDER BY p.created_at DESC, p.id DESC LIMIT $%d", len(args)+1)
	args = append(args, limit)

	return query, args
}


func (p *PostRepoImpl) listPosts(where string, args []any, limit int, cursor *paging.Cursor, logCode, messageID string) ([]Post, *responses.ErrorResponse) {
	// non-nil so an empty page serialises to [] instead of null
	posts := []Post{}

	query, args := pagedQuery(where, args, limit, cursor)

	if err := p.db_pool.Select(&posts, query, args...); err != nil {
		logs.NewCustomLog(logCode, fmt.Sprintf("failed to fetch posts: %v", err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: messageID,
			Err:       err,
		}
	}

	// ភ្ជាប់រូបទៅនឹង post
	for i := range posts {
		images, err := p.getImagesForPost(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Images = images
		posts[i].Link = p.getLinkForPost(posts[i].ID)
	}

	return posts, nil
}

// Narrows a feed to one hashtag.
//
// Appended to the caller's WHERE rather than baked into feedRowSelect because
// the cursor clause pagedQuery adds next numbers its placeholders off len(args)
// — the tag has to claim its number before that happens.
//
// Lowercased to meet the stored form: pkg/hashtag writes tags lowercased, so a
// link to #Otres and a link to #otres have to reach the same rows.
func withTag(where string, args []any, tag string) (string, []any) {
	tag = strings.ToLower(strings.TrimSpace(tag))
	if tag == "" {
		return where, args
	}

	args = append(args, tag)
	where += fmt.Sprintf(`
			AND EXISTS(
				SELECT 1 FROM tbl_post_hashtags h
				WHERE h.post_id = p.id AND h.tag = $%d
			)`, len(args))

	return where, args
}

// The tags carried by the most posts.
//
// All-time rather than over a recent window: with the table this young a window
// would empty the list rather than sharpen it. Ties break on the most recent
// post carrying the tag, so of two equally used tags the livelier one leads.
// A time window is the obvious refinement once there is enough history for one
// to mean something.
func (p *PostRepoImpl) TrendingTags(limit int) ([]TagCount, *responses.ErrorResponse) {
	// non-nil so an empty result serialises to [] instead of null
	out := []TagCount{}

	query := `SELECT h.tag, COUNT(*) AS posts
		FROM tbl_post_hashtags h
		JOIN tbl_posts p ON p.id = h.post_id AND p.deleted_at IS NULL
		GROUP BY h.tag
		ORDER BY COUNT(*) DESC, MAX(h.post_id) DESC, h.tag ASC
		LIMIT $1`

	if err := p.db_pool.Select(&out, query, limit); err != nil {
		logs.NewCustomLog("POST_DB_017", fmt.Sprintf("failed to fetch trending tags: %v", err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_trending_failed",
			Err:       err,
		}
	}

	return out, nil
}

func (p *PostRepoImpl) GetFeed(currentUserId int64, tag string, limit int, cursor *paging.Cursor) ([]Post, *responses.ErrorResponse) {
	where, args := withTag("", []any{currentUserId}, tag)
	return p.listPosts(where, args, limit, cursor, "POST_DB_003", "fetch_feed_failed")
}


func (p *PostRepoImpl) GetFollowingFeed(currentUserId int64, tag string, limit int, cursor *paging.Cursor) ([]Post, *responses.ErrorResponse) {
	where := `
			AND EXISTS(
				SELECT 1 FROM tbl_follows f
				WHERE f.follower_id = $1 AND f.following_id = p.user_id AND f.deleted_at IS NULL
			)`
	where, args := withTag(where, []any{currentUserId}, tag)
	return p.listPosts(where, args, limit, cursor, "POST_DB_009", "fetch_following_feed_failed")
}

// One author's posts, for a profile.
func (p *PostRepoImpl) GetPostsByUser(authorID int64, currentUserId int64, limit int, cursor *paging.Cursor) ([]Post, *responses.ErrorResponse) {
	return p.listPosts(" AND p.user_id = $2", []any{currentUserId, authorID}, limit, cursor, "POST_DB_010", "fetch_user_posts_failed")
}


func (p *PostRepoImpl) getImagesForPost(postID int64) ([]string, *responses.ErrorResponse) {
	var imagesUrl []string
	query := `SELECT image_url FROM tbl_post_images WHERE post_id = $1 ORDER BY "order" ASC`

	if err := p.db_pool.Select(&imagesUrl, query, postID); err != nil {
		logs.NewCustomLog("POST_DB_008", fmt.Sprintf("failed to fetch images for post %d: %v", postID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_images_failed",
			Err:       err,
		}
	}

	return imagesUrl, nil
}

// The line a notification shows under its sentence. Trimmed, because it sits in
// a list and pg_notify has 8000 bytes when live delivery is switched on.
func excerptOf(content string) string {
	runes := []rune(content)
	if len(runes) > 80 {
		return string(runes[:80])
	}
	return content
}
