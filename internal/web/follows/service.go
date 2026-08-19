package follows

import (
	// community package
	"errors"
	"github.com/jmoiron/sqlx"

	// internal package
	"kaifinn-api/pkg/responses"
)

type FollowService interface {
	ToggleFollow(followerID, followingID int64) (*FollowToggleResponse, *responses.ErrorResponse)
	GetFollowers(userID int64, viewerID int64) ([]FollowUser, *responses.ErrorResponse)
	GetFollowing(userID int64, viewerID int64) ([]FollowUser, *responses.ErrorResponse)
	GetStats(viewerID, userID int64) (*FollowStatsResponse, *responses.ErrorResponse)
}

type FollowServiceImpl struct {
	FollowRepo FollowRepo
}

func NewFollowServiceImpl(db_pool *sqlx.DB) *FollowServiceImpl {
	return &FollowServiceImpl{
		FollowRepo: NewFollowRepoImpl(db_pool),
	}
}

// ToggleFollow ដូច ToggleLike ដែរ៖ តាមដានបើមិនទាន់, ឈប់តាមដានបើតាមដានរួច
func (s *FollowServiceImpl) ToggleFollow(followerID, followingID int64) (*FollowToggleResponse, *responses.ErrorResponse) {
	// ការពារនៅ service ផង ទោះ DB មាន CHECK រួចហើយ — សារកំហុសនឹងច្បាស់ជាង
	// constraint violation
	if followerID == followingID {
		return nil, &responses.ErrorResponse{
			MessageID: "cannot_follow_self",
			Err:       errors.New("a user cannot follow themselves"),
		}
	}

	following, resp_err := s.FollowRepo.IsFollowing(followerID, followingID)
	if resp_err != nil {
		return nil, resp_err
	}

	if following {
		if err := s.FollowRepo.RemoveFollow(followerID, followingID); err != nil {
			return nil, err
		}
	} else {
		if err := s.FollowRepo.AddFollow(followerID, followingID); err != nil {
			return nil, err
		}
	}

	return &FollowToggleResponse{
		Following: !following,
	}, nil
}

// បញ្ជីទាំងនេះបំពេញ profile, ដូច្នេះកំណត់ត្រឹមចំនួនមួយសមរម្យ
// រហូតដល់មាន pagination
const followListLimit = 50

func (s *FollowServiceImpl) GetFollowers(userID int64, viewerID int64) ([]FollowUser, *responses.ErrorResponse) {
	return s.FollowRepo.ListFollowers(userID, viewerID, followListLimit)
}

func (s *FollowServiceImpl) GetFollowing(userID int64, viewerID int64) ([]FollowUser, *responses.ErrorResponse) {
	return s.FollowRepo.ListFollowing(userID, viewerID, followListLimit)
}

// GetStats បំពេញក្បាល profile ក្នុងការហៅតែម្ដង៖ ចំនួនទាំងពីរ
// បូកនឹងស្ថានភាពរបស់អ្នកមើល
func (s *FollowServiceImpl) GetStats(viewerID, userID int64) (*FollowStatsResponse, *responses.ErrorResponse) {
	followers, resp_err := s.FollowRepo.CountFollowers(userID)
	if resp_err != nil {
		return nil, resp_err
	}

	following, resp_err := s.FollowRepo.CountFollowing(userID)
	if resp_err != nil {
		return nil, resp_err
	}

	// profile ផ្ទាល់ខ្លួនមិនអាចតាមដានខ្លួនឯង, ដូច្នេះរំលងការសួរ
	isFollowing := false
	if viewerID != userID {
		isFollowing, resp_err = s.FollowRepo.IsFollowing(viewerID, userID)
		if resp_err != nil {
			return nil, resp_err
		}
	}

	// ទិសផ្ទុយ៖ តើគេតាមដានអ្នកមើលវិញឬទេ. ការសួរតែមួយបន្ថែម ហើយវាជា
	// អ្វីដែលធ្វើឲ្យប៊ូតុងអាចនិយាយថា "Follow back"
	followsYou := false
	if viewerID != userID {
		followsYou, resp_err = s.FollowRepo.IsFollowing(userID, viewerID)
		if resp_err != nil {
			return nil, resp_err
		}
	}

	return &FollowStatsResponse{
		FollowerCount:  followers,
		FollowingCount: following,
		IsFollowing:    isFollowing,
		FollowsYou:     followsYou,
	}, nil
}
