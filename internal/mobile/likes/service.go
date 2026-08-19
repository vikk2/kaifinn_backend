package likes

import (
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type LikeService interface{
	ToggleLike(userID, postID int64) (*LikeToggleResponse, *responses.ErrorResponse)
	GetLikers(postID int64) ([]Liker, *responses.ErrorResponse)
}

type LikeServiceImpl struct{
	LikeRepo LikeRepo
}

func NewLikeServiceImpl(db_pool *sqlx.DB) *LikeServiceImpl{
	return &LikeServiceImpl{
		LikeRepo: NewLikeRepoImpl(db_pool),
	}
}

func (s *LikeServiceImpl) ToggleLike(userID, postID int64) (*LikeToggleResponse, *responses.ErrorResponse){
	result_bool, resp_err := s.LikeRepo.IsLiked(userID, postID)
	if resp_err != nil {
		return nil, resp_err
	}

	if result_bool {
		err := s.LikeRepo.RemoveLike(userID, postID)
		if err != nil {
			return nil, err
		}
	} else {
		err := s.LikeRepo.AddLike(userID, postID)
		if err != nil {
			return nil, err
		}
	}

	count, resp_err := s.LikeRepo.CountLikes(postID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &LikeToggleResponse{
		Liked: !result_bool,
		LikeCount: count,
	}, nil
}

// បង្ហាញតែ avatar ពីរបីនៅលើ post detail, ដូច្នេះមិនចាំបាច់ទាញអ្នក like ទាំងអស់
const likersLimit = 10

func (s *LikeServiceImpl) GetLikers(postID int64) ([]Liker, *responses.ErrorResponse){
	return s.LikeRepo.ListLikers(postID, likersLimit)
}
