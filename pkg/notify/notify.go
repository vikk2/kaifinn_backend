// Package notify writes the rows behind "X liked your post".
//
// It lives in pkg/ rather than in a feature module because four different
// modules raise notifications — likes, comments, follows, share — on both the
// web and mobile prefixes. Eight packages importing one of their siblings
// would be a tangle; they all import this instead.
//
// Nothing here returns an error to its caller. A notification that fails to
// write must never fail the thing it is about: the like is already recorded,
// and losing the "someone liked this" is a smaller harm than losing the like.
package notify

import (
	"fmt"
	"regexp"
	"strings"

	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/logs"

	"github.com/jmoiron/sqlx"
)


func Create(
	db *sqlx.DB,
	userID int64,
	typeID int,
	actorID int64,
	postID *int64,
	subject string,
	description string,
	action string,
	collapse bool,
) {
	// nobody needs telling about their own doing
	if userID == actorID {
		return
	}

	if collapse && bump(db, userID, typeID, actorID, postID) {
		return
	}

	query := `INSERT INTO tbl_notifications
		(user_id, notification_type_id, actor_id, post_id, subject, description, action, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $3)`

	if _, err := db.Exec(query, userID, typeID, actorID, postID, subject, description, action); err != nil {
		logs.NewCustomLog("NOTIFY_001", fmt.Sprintf("failed to write notification for user %d: %v", userID, err), "error")
	}
}

// bump moves an existing notification back to the top and marks it unread,
// when the same person has already done the same thing to the same target.
// Reports whether it found one.
//
// IS NOT DISTINCT FROM rather than `=`: post_id is null for a follow, and in
// SQL null = null is null, so a plain equals would never match one.
func bump(db *sqlx.DB, userID int64, typeID int, actorID int64, postID *int64) bool {
	query := `UPDATE tbl_notifications
		SET created_at = CURRENT_TIMESTAMP,
		    updated_at = CURRENT_TIMESTAMP,
		    is_read = FALSE,
		    read_at = NULL
		WHERE user_id = $1
		  AND notification_type_id = $2
		  AND actor_id = $3
		  AND post_id IS NOT DISTINCT FROM $4
		  AND deleted_at IS NULL`

	result, err := db.Exec(query, userID, typeID, actorID, postID)
	if err != nil {
		logs.NewCustomLog("NOTIFY_002", fmt.Sprintf("failed to bump notification for user %d: %v", userID, err), "error")
		return false
	}

	rows, _ := result.RowsAffected()
	return rows > 0
}

// PostOwner returns who wrote a post, so a module that only knows the post id
// can still tell the right person. Zero when the post is gone.
func PostOwner(db *sqlx.DB, postID int64) int64 {
	var userID int64
	if err := db.Get(&userID, `SELECT user_id FROM tbl_posts WHERE id = $1 AND deleted_at IS NULL`, postID); err != nil {
		return 0
	}
	return userID
}

func Like(db *sqlx.DB, actorID, postID int64) {
	owner := PostOwner(db, postID)
	if owner == 0 {
		return
	}
	Create(db, owner, constants.Notify_like, actorID, &postID,
		"liked your post", "", fmt.Sprintf("post:%d", postID), true)
}

func Comment(db *sqlx.DB, actorID, postID int64, excerpt string) {
	owner := PostOwner(db, postID)
	if owner == 0 {
		return
	}
	Create(db, owner, constants.Notify_comment, actorID, &postID,
		"commented on your post", excerpt, fmt.Sprintf("post:%d", postID), false)
}

func Reply(db *sqlx.DB, actorID, parentAuthorID, postID int64, excerpt string) {
	Create(db, parentAuthorID, constants.Notify_reply, actorID, &postID,
		"replied to your comment", excerpt, fmt.Sprintf("post:%d", postID), false)
}

func Share(db *sqlx.DB, actorID, postID int64) {
	owner := PostOwner(db, postID)
	if owner == 0 {
		return
	}
	Create(db, owner, constants.Notify_share, actorID, &postID,
		"shared your post", "", fmt.Sprintf("post:%d", postID), true)
}

func Follow(db *sqlx.DB, actorID, followedID int64) {
	Create(db, followedID, constants.Notify_follow, actorID, nil,
		"started following you", "", fmt.Sprintf("profile:%d", actorID), true)
}


var mentionPattern = regexp.MustCompile(`@([a-zA-Z0-9_.]+)`)

func Mentions(
	db *sqlx.DB,
	actorID, postID int64,
	content string,
	alreadyTold int64,
	excerpt string,
	subject string,
	collapse bool,
) {
	matches := mentionPattern.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return
	}

	// one notification per person however many times they are named
	seen := map[string]bool{}
	names := []string{}
	for _, match := range matches {
		name := strings.ToLower(match[1])
		if seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, match[1])
	}

	for _, name := range names {
		var userID int64
		// case-insensitive: someone typing @Vannda means @VannDa
		query := `SELECT id FROM tbl_users WHERE LOWER(username) = LOWER($1) AND deleted_at IS NULL`
		if err := db.Get(&userID, query, name); err != nil {
			// a name that is not a user is just text
			continue
		}

		if userID == alreadyTold {
			continue
		}

		Create(db, userID, constants.Notify_mention, actorID, &postID,
			subject, excerpt, fmt.Sprintf("post:%d", postID), collapse)
	}
}
