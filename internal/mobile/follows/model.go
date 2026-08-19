package follows

import "time"

// Follow គឺជាទំនាក់ទំនងរវាង FollowerID តាមដាន FollowingID.
// គូនេះគឺជា key គ្មាន id ដាច់ដោយឡែកទេ
type Follow struct {
	FollowerID  int64     `db:"follower_id" json:"follower_id"`
	FollowingID int64     `db:"following_id" json:"following_id"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

// follow toggle
type FollowToggleResponse struct {
	Following bool `json:"following"`
}

// FollowUser គឺជាមនុស្សម្នាក់ក្នុងបញ្ជី follower ឬ following
type FollowUser struct {
	ID        int64   `db:"id" json:"id"`
	FirstName *string `db:"first_name" json:"first_name"`
	LastName  *string `db:"last_name" json:"last_name"`
	Username  string  `db:"username" json:"username"`
	AvatarURL *string `db:"avatar_url" json:"avatar_url"`
	IsFollowing bool  `db:"is_following" json:"is_following"`
}

// FollowStatsResponse គឺជាអ្វីដែល profile ត្រូវការ ចំនួនទាំងពីរ
type FollowStatsResponse struct {
	FollowerCount  int64 `json:"follower_count"`
	FollowingCount int64 `json:"following_count"`
	IsFollowing    bool  `json:"is_following"`
	FollowsYou     bool  `json:"follows_you"`
}

