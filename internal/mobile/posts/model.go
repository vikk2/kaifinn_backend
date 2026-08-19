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
	AuthorAvatarURL   *string    `db:"author_avatar_url" json:"author_avatar_url"`
	LikeCount         int64      `db:"like_count" json:"like_count"`
	CommentCount      int64      `db:"comment_count" json:"comment_count"`
	ShareCount        int64      `db:"share_count" json:"share_count"`
	IsLiked           bool       `db:"is_liked" json:"is_liked"`
	IsFollowingAuthor bool       `db:"is_following_author" json:"is_following_author"`
	AuthorFollowsYou  bool       `db:"author_follows_you" json:"author_follows_you"`
	// the preview card for the URL in the text, null when the post names none
	Link *PostLink `db:"-" json:"link"`
	// Free-text place name the author typed. Null when they named none — see
	// db/007_post_locations.sql for why it is a column rather than a table.
	Location *string `db:"location" json:"location"`
}

// PostLink is a snapshot taken when the post was created, not a live read of
// the page. Everything but the URL is nullable: a page that could not be read
// still leaves a link worth showing.
type PostLink struct {
	URL         string  `db:"url" json:"url"`
	Title       *string `db:"title" json:"title"`
	Description *string `db:"description" json:"description"`
	ImageURL    *string `db:"image_url" json:"image_url"`
	SiteName    *string `db:"site_name" json:"site_name"`
}

type CreatePostRequest struct {
	// post ខ្លះអាចរូបសុទ្ធ ឬ អក្សរសុទ្ធ
	Content   string   `json:"content" validate:"required_without=ImageURLs,max=500"`
	ImageURLs []string `json:"image_urls" validate:"required_without=Content,max=10,dive,url"` // max 10 ហើយ dive check detail item នីមួួយៗទៅលើ url
	// The URL the composer previewed, if the author kept the card. ONLY the
	// URL: the server reads the page itself, so a caller cannot post someone
	// else's link under a title of their own choosing.
	LinkURL string `json:"link_url" validate:"omitempty,url"`
	// A place name, not a location a post can stand on its own with: it never
	// satisfies required_without, so "a location and nothing else" is not a post.
	Location string `json:"location" validate:"omitempty,max=100"`
}

// The words, and the link that goes with them. Attachments stay as they were.
//
// This carries link_url now that the phone has a composer that can see links:
// sending none removes the card, exactly as on the web. Before that it was
// deliberately absent, so that editing a typo from a phone could not destroy
// a preview attached from the web.
type UpdatePostRequest struct {
	Content string `json:"content" validate:"max=500"`
	LinkURL string `json:"link_url" validate:"omitempty,url"`
	// Empty clears it, the same way an empty LinkURL drops the preview.
	Location string `json:"location" validate:"omitempty,max=100"`
}

type PostResponse struct {
	Post Post `json:"post"`
}

type PostListResponse struct {
	Posts []Post `json:"posts"`

	// Where the next page starts, or null when this was the last one. Opaque
	// to the client: it hands back whatever it was given and never builds one,
	// so the format stays ours to change.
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
