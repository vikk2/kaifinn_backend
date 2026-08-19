package articles

import (
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type ArticleService interface {
	ArticleFeed(viewerID int64) (*ArticleListResponse, *responses.ErrorResponse)
	CreateArticle(authorID int64, req CreateArticleRequest) (*ArticleResponse, *responses.ErrorResponse)
	UpdateArticle(articleID, authorID int64, req UpdateArticleRequest) (*ArticleResponse, *responses.ErrorResponse)
	DeleteArticle(articleID, authorID int64) *responses.ErrorResponse
	ShowArticleDetail(articleID int64, viewerID int64) (*ArticleResponse, *responses.ErrorResponse)
	ToggleLike(userID, articleID int64) (*ArticleLikeResponse, *responses.ErrorResponse)
	CreateComment(userID, articleID int64, req CreateArticleCommentRequest) (*ArticleCommentResponse, *responses.ErrorResponse)
	ShowComments(articleID int64) (*ArticleCommentListResponse, *responses.ErrorResponse)
	DeleteComment(userID, commentID int64) *responses.ErrorResponse
}

type ArticleServiceImpl struct {
	ArticleRepo ArticleRepo
}

func NewArticleServiceImpl(db_pool *sqlx.DB) *ArticleServiceImpl {
	return &ArticleServiceImpl{
		ArticleRepo: NewArticleRepoImpl(db_pool),
	}
}

func (s *ArticleServiceImpl) ArticleFeed(viewerID int64) (*ArticleListResponse, *responses.ErrorResponse) {
	articles, resp_err := s.ArticleRepo.ArticleFeed(viewerID)
	if resp_err != nil {
		return nil, resp_err
	}

	if articles == nil {
		articles = []ArticleSummary{}
	}

	return &ArticleListResponse{
		Articles: articles,
	}, nil
}

func (s *ArticleServiceImpl) ShowArticleDetail(articleID int64, viewerID int64) (*ArticleResponse, *responses.ErrorResponse) {
	article, resp_err := s.ArticleRepo.ShowArticleDetail(articleID, viewerID)
	if resp_err != nil {
		return nil, resp_err
	}

	_ = s.ArticleRepo.BumpViewCount(articleID)
	article.ViewCount++

	return &ArticleResponse{
		Article: *article,
	}, nil
}

func (s *ArticleServiceImpl) ToggleLike(userID, articleID int64) (*ArticleLikeResponse, *responses.ErrorResponse) {
	liked, resp_err := s.ArticleRepo.IsLiked(userID, articleID)
	if resp_err != nil {
		return nil, resp_err
	}

	if liked {
		if err := s.ArticleRepo.RemoveLike(userID, articleID); err != nil {
			return nil, err
		}
	} else {
		if err := s.ArticleRepo.AddLike(userID, articleID); err != nil {
			return nil, err
		}
	}

	count, err := s.ArticleRepo.CountLikes(articleID)
	if err != nil {
		return nil, err
	}

	return &ArticleLikeResponse{
		Liked: !liked,
		LikeCount: count,
	}, nil
}


func (s *ArticleServiceImpl) CreateArticle(authorID int64, req CreateArticleRequest) (*ArticleResponse, *responses.ErrorResponse) {
	article, resp_err := s.ArticleRepo.CreateArticle(authorID, req)
	if resp_err != nil {
		return nil, resp_err
	}

	return &ArticleResponse{Article: *article}, nil
}

func (s *ArticleServiceImpl) UpdateArticle(articleID, authorID int64, req UpdateArticleRequest) (*ArticleResponse, *responses.ErrorResponse) {
	article, resp_err := s.ArticleRepo.UpdateArticle(articleID, authorID, req)
	if resp_err != nil {
		return nil, resp_err
	}

	return &ArticleResponse{Article: *article}, nil
}

func (s *ArticleServiceImpl) DeleteArticle(articleID, authorID int64) *responses.ErrorResponse {
	return s.ArticleRepo.DeleteArticle(articleID, authorID)
}

func (s *ArticleServiceImpl) CreateComment(userID, articleID int64, req CreateArticleCommentRequest) (*ArticleCommentResponse, *responses.ErrorResponse) {
	comment, resp_err := s.ArticleRepo.CreateComment(userID, articleID, req)
	if resp_err != nil {
		return nil, resp_err
	}

	return &ArticleCommentResponse{
		Comment: *comment,
	}, nil
}

func (s *ArticleServiceImpl) ShowComments(articleID int64) (*ArticleCommentListResponse, *responses.ErrorResponse) {
	comments, resp_err := s.ArticleRepo.ListComments(articleID)
	if resp_err != nil {
		return nil, resp_err
	}

	// ដូចខាងលើ — អត្ថបទដែលគ្មាន comment ត្រូវឆ្លើយ `[]`
	if comments == nil {
		comments = []ArticleComment{}
	}

	return &ArticleCommentListResponse{
		Comments: comments,
	}, nil
}

func (s *ArticleServiceImpl) DeleteComment(userID, commentID int64) *responses.ErrorResponse {
	return s.ArticleRepo.DeleteComment(userID, commentID)
}
