package comments

import (
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type CommentService interface {
	CreateComment(userID, postID int64, req CreateCommentRequest) (*CommentResponse, *responses.ErrorResponse)
	ShowCommentInPost(postID int64) (*CommentListResponse, *responses.ErrorResponse)
	ShowReplies(commentID int64) (*CommentListResponse, *responses.ErrorResponse)
	UpdateComment(commentID int64, userID int64, req UpdateCommentRequest) (*CommentResponse, *responses.ErrorResponse)
	DeleteComment(commentID int64, userID int64) *responses.ErrorResponse
}

type CommentServiceImpl struct{
	CommentRepo CommentRepo
}

func NewCommentServiceImpl(db_pool *sqlx.DB) *CommentServiceImpl{
	return &CommentServiceImpl{
		CommentRepo: NewCommentRepoImpl(db_pool),
	}
}

func (s *CommentServiceImpl) CreateComment(userID, postID int64, req CreateCommentRequest) (*CommentResponse, *responses.ErrorResponse){
	comment, resp_err := s.CommentRepo.CreateComment(userID, postID, req) 
	if resp_err != nil {
		return nil, resp_err
	}

	return &CommentResponse{
		Comment: *comment,
	}, nil
}

func (s *CommentServiceImpl) ShowCommentInPost(postID int64) (*CommentListResponse, *responses.ErrorResponse){
	comments, resp_err := s.CommentRepo.GetCommentsByPostID(postID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &CommentListResponse{
		Comments: comments,
	}, nil
}

func (s *CommentServiceImpl) ShowReplies(commentID int64) (*CommentListResponse, *responses.ErrorResponse){
	replies, resp_err := s.CommentRepo.GetRepliesByCommentID(commentID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &CommentListResponse{
		Comments: replies,
	}, nil
}

func (s *CommentServiceImpl) UpdateComment(commentID int64, userID int64, req UpdateCommentRequest) (*CommentResponse, *responses.ErrorResponse){
	comment, resp_err := s.CommentRepo.UpdateComment(commentID, userID, req)
	if resp_err != nil {
		return nil, resp_err
	}

	return &CommentResponse{
		Comment: *comment,
	}, nil
}

func (s *CommentServiceImpl) DeleteComment(commentID int64, userID int64) *responses.ErrorResponse{
	err := s.CommentRepo.DeleteComment(commentID, userID)
	if err != nil {
		return err
	}

	return nil
}