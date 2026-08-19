package posts

import (
	"kaifinn-api/pkg/paging"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type PostService interface {
	CreatePost(userID int64, req CreatePostRequest) (*PostResponse, *responses.ErrorResponse)
	GetFeed(currentUserId int64, tag string, limit int, cursor *paging.Cursor) (*PostListResponse, *responses.ErrorResponse)
	GetFollowingFeed(currentUserId int64, tag string, limit int, cursor *paging.Cursor) (*PostListResponse, *responses.ErrorResponse)
	TrendingTags(limit int) (*TrendingListResponse, *responses.ErrorResponse)
	GetPostsByUser(authorID int64, currentUserId int64, limit int, cursor *paging.Cursor) (*PostListResponse, *responses.ErrorResponse)
	GetPostByID(postID int64, currentUserId int64) (*PostResponse, *responses.ErrorResponse)
	UpdatePost(postID int64, userID int64, req UpdatePostRequest) (*PostResponse, *responses.ErrorResponse)
	DeletePost(postID int64, userID int64) *responses.ErrorResponse
	SearchLocations(query string, limit int) (*LocationListResponse, *responses.ErrorResponse)
}

type PostServiceImpl struct {
	PostRepo PostRepo
}

func NewPostServiceImpl(db_pool *sqlx.DB) *PostServiceImpl {
	return &PostServiceImpl{
		PostRepo: NewPostRepoImpl(db_pool),
	}
}

func (s *PostServiceImpl) CreatePost(userID int64, req CreatePostRequest) (*PostResponse, *responses.ErrorResponse) {
	post, resp_err := s.PostRepo.CreatePost(userID, req)
	if resp_err != nil {
		return nil, resp_err
	}

	return &PostResponse{
		Post: *post,
	}, nil
}

func (s *PostServiceImpl) GetFeed(currentUserId int64, tag string, limit int, cursor *paging.Cursor) (*PostListResponse, *responses.ErrorResponse) {
	posts, resp_err := s.PostRepo.GetFeed(currentUserId, tag, limit, cursor)
	if resp_err != nil {
		return nil, resp_err
	}

	return &PostListResponse{
		Posts:      posts,
		NextCursor: nextCursor(posts, limit),
	}, nil
}

func (s *PostServiceImpl) GetFollowingFeed(currentUserId int64, tag string, limit int, cursor *paging.Cursor) (*PostListResponse, *responses.ErrorResponse) {
	posts, resp_err := s.PostRepo.GetFollowingFeed(currentUserId, tag, limit, cursor)
	if resp_err != nil {
		return nil, resp_err
	}

	return &PostListResponse{
		Posts:      posts,
		NextCursor: nextCursor(posts, limit),
	}, nil
}

func (s *PostServiceImpl) GetPostsByUser(authorID int64, currentUserId int64, limit int, cursor *paging.Cursor) (*PostListResponse, *responses.ErrorResponse) {
	posts, resp_err := s.PostRepo.GetPostsByUser(authorID, currentUserId, limit, cursor)
	if resp_err != nil {
		return nil, resp_err
	}

	return &PostListResponse{
		Posts:      posts,
		NextCursor: nextCursor(posts, limit),
	}, nil
}

func (s *PostServiceImpl) GetPostByID(postID int64, currentUserId int64) (*PostResponse, *responses.ErrorResponse) {
	post, resp_err := s.PostRepo.GetPostByID(postID, currentUserId)
	if resp_err != nil {
		return nil, resp_err
	}

	return &PostResponse{
		Post: *post,
	}, nil
}

func (s *PostServiceImpl) DeletePost(postID int64, userID int64) *responses.ErrorResponse {
	err := s.PostRepo.DeletePost(postID, userID)
	if err != nil {
		return err
	}

	return nil
}

func (s *PostServiceImpl) UpdatePost(postID int64, userID int64, req UpdatePostRequest) (*PostResponse, *responses.ErrorResponse) {
	post, resp_err := s.PostRepo.UpdatePost(postID, userID, req)
	if resp_err != nil {
		return nil, resp_err
	}

	return &PostResponse{
		Post: *post,
	}, nil
}


func nextCursor(posts []Post, limit int) *string {
	if len(posts) < limit {
		return nil
	}

	last := posts[len(posts)-1]
	encoded := paging.Encode(paging.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	return &encoded
}

func (s *PostServiceImpl) SearchLocations(query string, limit int) (*LocationListResponse, *responses.ErrorResponse) {
	locations, resp_err := s.PostRepo.SearchLocations(query, limit)
	if resp_err != nil {
		return nil, resp_err
	}

	return &LocationListResponse{
		Locations: locations,
	}, nil
}

func (s *PostServiceImpl) TrendingTags(limit int) (*TrendingListResponse, *responses.ErrorResponse) {
	tags, resp_err := s.PostRepo.TrendingTags(limit)
	if resp_err != nil {
		return nil, resp_err
	}

	return &TrendingListResponse{
		Tags: tags,
	}, nil
}
