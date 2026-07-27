package posts

import (
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type PostService interface{
	CreatePost(userID int64, req CreatePostRequest) (*PostResponse, *responses.ErrorResponse)
	GetFeed(currentUserId int64) (*PostListResponse, *responses.ErrorResponse)
	GetPostsByUser(authorID int64, currentUserId int64) (*PostListResponse, *responses.ErrorResponse)
	GetPostByID(postID int64, currentUserId int64) (*PostResponse, *responses.ErrorResponse)
	DeletePost(postID int64, userID int64) *responses.ErrorResponse
}

type PostServiceImpl struct{
	PostRepo PostRepo
}

func NewPostServiceImpl(db_pool *sqlx.DB) *PostServiceImpl{
	return &PostServiceImpl{
		PostRepo: NewPostRepoImpl(db_pool),
	}
}

func (s *PostServiceImpl) CreatePost(userID int64, req CreatePostRequest) (*PostResponse, *responses.ErrorResponse){
	post, resp_err := s.PostRepo.CreatePost(userID, req)
	if resp_err != nil{
		return nil, resp_err
	}

	return &PostResponse{
		Post: *post,
	}, nil
}

func (s *PostServiceImpl) GetFeed(currentUserId int64) (*PostListResponse, *responses.ErrorResponse){
	post, resp_err := s.PostRepo.GetFeed(currentUserId)
	if resp_err != nil {
		return nil, resp_err
	}

	return &PostListResponse{
		Posts: post,
	}, nil
}

func (s *PostServiceImpl) GetPostsByUser(authorID int64, currentUserId int64) (*PostListResponse, *responses.ErrorResponse){
	posts, resp_err := s.PostRepo.GetPostsByUser(authorID, currentUserId)
	if resp_err != nil {
		return nil, resp_err
	}

	return &PostListResponse{
		Posts: posts,
	}, nil
}

func (s *PostServiceImpl) GetPostByID(postID int64, currentUserId int64) (*PostResponse, *responses.ErrorResponse){
	post, resp_err := s.PostRepo.GetPostByID(postID, currentUserId)
	if resp_err != nil{
		return nil, resp_err
	}

	return &PostResponse{
		Post: *post,
	}, nil
}

func (s *PostServiceImpl) DeletePost(postID int64, userID int64) *responses.ErrorResponse{
	err := s.PostRepo.DeletePost(postID, userID)
	if err != nil{
		return err
	}
	
	return nil
}