package posts

import (
	"kaifinn-api/pkg/utils"
	"time"

	"github.com/gofiber/fiber/v3"
)

type Post struct {
	ID                int64      `db:"id" json:"id"`
	UserID            int64      `db:"user_id" json:"user_id"`
	Content           string     `db:"content" json:"content"`
	CreatedAt         time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt         *time.Time `db:"updated_at" json:"updated_at"`
	Images            []string   `db:"-" json:"images"`
	AuthorUsername    string     `db:"author_username" json:"author_username"`
	AuthorFirstName   *string    `db:"author_first_name" json:"author_first_name"`
	AuthorLastName    *string    `db:"author_last_name" json:"author_last_name"`
	AuthorAvatarURL   *string    `db:"author_avatar_url" json:"author_avatar_url"`
	LikeCount         int64      `db:"like_count" json:"like_count"`
	CommentCount      int64      `db:"comment_count" json:"comment_count"`
	ShareCount        int64      `db:"share_count" json:"share_count"`
	IsLiked           bool       `db:"is_liked" json:"is_liked"`
	IsFollowingAuthor bool       `db:"is_following_author" json:"is_following_author"`
	AuthorFollowsYou  bool       `db:"author_follows_you" json:"author_follows_you"`
	Link              *PostLink  `db:"-" json:"link"`
	// Free-text place name the author typed. Null when they named none — see
	// db/007_post_locations.sql for why it is a column rather than a table.
	Location *string `db:"location" json:"location"`
}

type PostLink struct {
	URL         string  `db:"url" json:"url"`
	Title       *string `db:"title" json:"title"`
	Description *string `db:"description" json:"description"`
	ImageURL    *string `db:"image_url" json:"image_url"`
	SiteName    *string `db:"site_name" json:"site_name"`
}

type CreatePostRequest struct {
	Content   string   `json:"content" validate:"required_without=ImageURLs,max=500"`
	ImageURLs []string `json:"image_urls" validate:"required_without=Content,max=10,dive,url"` // max 10 ហើយ dive check detail item នីមួួយៗទៅលើ url
	LinkURL   string   `json:"link_url" validate:"omitempty,url"`
	// A place name, not a location a post can stand on its own with: it never
	// satisfies required_without, so "a location and nothing else" is not a post.
	Location string `json:"location" validate:"omitempty,max=100"`
}

type UpdatePostRequest struct {
	Content string `json:"content" validate:"max=500"`
	LinkURL string `json:"link_url" validate:"omitempty,url"`
	// Empty clears it, the same way an empty LinkURL drops the preview.
	Location string `json:"location" validate:"omitempty,max=100"`
}

// A place someone has already posted from, offered as a suggestion in the
// composer. `Uses` is how many posts name it: the picker leads with the places
// people actually use, and it is what makes a typed spelling settle into one
// canonical form over time instead of drifting into near-duplicates.
type LocationSuggestion struct {
	Name string `db:"name" json:"name"`
	Uses int64  `db:"uses" json:"uses"`
}

// A hashtag and how many posts carry it — the real version of what the feed's
// topic bar and the sidebar leaderboard used to show from a hardcoded list.
type TagCount struct {
	Tag   string `db:"tag" json:"tag"`
	Posts int64  `db:"posts" json:"posts"`
}

type TrendingListResponse struct {
	Tags []TagCount `json:"tags"`
}

type LocationListResponse struct {
	Locations []LocationSuggestion `json:"locations"`
}

type PostResponse struct {
	Post Post `json:"post"`
}

type PostListResponse struct {
	Posts []Post `json:"posts"`
	NextCursor *string `json:"next_cursor"`
}

func (p *CreatePostRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Body(p); err != nil {
		return err
	}

	if err := v.Validate(p); err != nil {
		return err
	}
	return nil
}

func (p *UpdatePostRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Body(p); err != nil {
		return err
	}

	if err := v.Validate(p); err != nil {
		return err
	}
	return nil
}
