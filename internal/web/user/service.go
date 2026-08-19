package user

import (
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type UserService interface{
	UpdateProfile(userID int64, req UpdateProfileRequest) (*ProfileResponse, *responses.ErrorResponse)
	GetProfile(userID int64) (*ProfileResponse, *responses.ErrorResponse)
	GetPublicProfile(userID int64) (*PublicProfileResponse, *responses.ErrorResponse)
	GetPublicProfileByUsername(username string) (*PublicProfileResponse, *responses.ErrorResponse)
	SearchUsers(query string, limit int) (*UserListResponse, *responses.ErrorResponse)
	GetSuggestions(currentUserId int64, limit int) (*UserListResponse, *responses.ErrorResponse)
}

type UserServiceImpl struct{
	Repo UserRepo
}

func NewUserServiceImpl(db_pool *sqlx.DB) *UserServiceImpl{
	return &UserServiceImpl{
		Repo: NewUserRepoImpl(db_pool),
	}
}

func (s *UserServiceImpl) UpdateProfile(userID int64, req UpdateProfileRequest) (*ProfileResponse, *responses.ErrorResponse) {
	user, resp_err := s.Repo.UpdateProfile(userID, req)
	if resp_err != nil {
		return nil, resp_err
	}

	return &ProfileResponse{
		User: *user,
	}, nil
}

func (s *UserServiceImpl) GetProfile(userID int64) (*ProfileResponse, *responses.ErrorResponse){
	user, resp_err := s.Repo.GetUserByID(userID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &ProfileResponse{
		User: *user, // response ទៅជាទម្រង់ជា struct
	}, nil
}

func (s *UserServiceImpl) GetSuggestions(currentUserId int64, limit int) (*UserListResponse, *responses.ErrorResponse){
	users, resp_err := s.Repo.GetSuggestions(currentUserId, limit)
	if resp_err != nil {
		return nil, resp_err
	}

	return &UserListResponse{
		Users: users,
	}, nil
}

func (s *UserServiceImpl) GetPublicProfile(userID int64) (*PublicProfileResponse, *responses.ErrorResponse){
	user, resp_err := s.Repo.GetPublicUserByID(userID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &PublicProfileResponse{
		User: *user,
	}, nil
}

func (s *UserServiceImpl) GetPublicProfileByUsername(username string) (*PublicProfileResponse, *responses.ErrorResponse) {
	user, resp_err := s.Repo.GetPublicUserByUsername(username)
	if resp_err != nil {
		return nil, resp_err
	}

	return &PublicProfileResponse{User: *user}, nil
}

func (s *UserServiceImpl) SearchUsers(query string, limit int) (*UserListResponse, *responses.ErrorResponse) {
	users, resp_err := s.Repo.SearchUsers(query, limit)
	if resp_err != nil {
		return nil, resp_err
	}

	return &UserListResponse{Users: users}, nil
}
