package follows

import (
	"errors"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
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


func (s *FollowServiceImpl) ToggleFollow(followerID, followingID int64) (*FollowToggleResponse, *responses.ErrorResponse) {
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

func (s *FollowServiceImpl) GetStats(viewerID, userID int64) (*FollowStatsResponse, *responses.ErrorResponse) {
	followers, resp_err := s.FollowRepo.CountFollowers(userID)
	if resp_err != nil {
		return nil, resp_err
	}

	following, resp_err := s.FollowRepo.CountFollowing(userID)
	if resp_err != nil {
		return nil, resp_err
	}

	isFollowing := false
	if viewerID != userID {
		isFollowing, resp_err = s.FollowRepo.IsFollowing(viewerID, userID)
		if resp_err != nil {
			return nil, resp_err
		}
	}

	// តើគេ follow យើងវិញអត់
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
