package share

import (
	"errors"
	"fmt"
	"kaifinn-api/pkg/responses"
	"os"

	"github.com/jmoiron/sqlx"
)

type ShareService interface {
	RecordShare(userID, postID int64, channel string) (*ShareResponse, *responses.ErrorResponse)
	UnshareFromProfile(userID, postID int64) (*ShareResponse, *responses.ErrorResponse)
	GetProfileShares(userID, viewerID int64) ([]SharedPost, *responses.ErrorResponse)
}

type ShareServiceImpl struct {
	ShareRepo ShareRepo
}

func NewShareServiceImpl(db_pool *sqlx.DB) *ShareServiceImpl {
	return &ShareServiceImpl{
		ShareRepo: NewShareRepoImpl(db_pool),
	}
}

var allowedChannels = map[string]bool{
	"native":       true,
	"copy_link":    true,
	"telegram":     true,
	"facebook":     true,
	ProfileChannel: true,
}

const defaultChannel = "native"

func (s *ShareServiceImpl) RecordShare(userID, postID int64, channel string) (*ShareResponse, *responses.ErrorResponse) {
	if channel == "" {
		channel = defaultChannel
	}

	// validate
	if !allowedChannels[channel] {
		return nil, &responses.ErrorResponse{
			MessageID: "invalid_share_channel",
			Err:       fmt.Errorf("unknown share channel %q", channel),
		}
	}

	// check if post exists
	exists, resp_err := s.ShareRepo.PostExists(postID)
	if resp_err != nil {
		return nil, resp_err
	}
	if !exists {
		return nil, &responses.ErrorResponse{
			MessageID: "share_post_not_found",
			Err:       errors.New("post does not exist or was deleted"),
		}
	}

	if channel == ProfileChannel {
		already, resp_err := s.ShareRepo.IsSharedToProfile(userID, postID)
		if resp_err != nil {
			return nil, resp_err
		}
		if already {
			return s.shareState(postID, true)
		}
	}

	if err := s.ShareRepo.AddShare(userID, postID, channel); err != nil {
		return nil, err
	}

	return s.shareState(postID, channel == ProfileChannel)
}

func (s *ShareServiceImpl) UnshareFromProfile(userID, postID int64) (*ShareResponse, *responses.ErrorResponse) {
	if err := s.ShareRepo.RemoveProfileShare(userID, postID); err != nil {
		return nil, err
	}

	return s.shareState(postID, false)
}

func (s *ShareServiceImpl) GetProfileShares(userID, viewerID int64) ([]SharedPost, *responses.ErrorResponse) {
	posts, resp_err := s.ShareRepo.ListProfileShares(userID, viewerID)
	if resp_err != nil {
		return nil, resp_err
	}

	for i := range posts {
		images, err := s.ShareRepo.GetImagesForPost(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Images = images
	}

	return posts, nil
}


func (s *ShareServiceImpl) shareState(postID int64, onProfile bool) (*ShareResponse, *responses.ErrorResponse) {
	count, resp_err := s.ShareRepo.CountShares(postID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &ShareResponse{
		ShareCount:      count,
		URL:             postURL(postID),
		SharedToProfile: onProfile,
	}, nil
}

// post url
func postURL(postID int64) string {
	base := os.Getenv("WEB_BASE_URL")
	if base == "" {
		base = "http://localhost:3000"
	}
	return fmt.Sprintf("%s/posts/%d", base, postID)
}
