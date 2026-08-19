package articles

import (
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"kaifinn-api/pkg/utils"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobileArticleHandler struct {
	ArticleService ArticleService
}

func NewMobileArticleHandler(db_pool *sqlx.DB) *MobileArticleHandler {
	return &MobileArticleHandler{
		ArticleService: NewArticleServiceImpl(db_pool),
	}
}

func (h *MobileArticleHandler) ShowFeed(c fiber.Ctx) error {
	viewerId := c.Locals("user_id").(int64)

	articles, resp_err := h.ArticleService.ArticleFeed(viewerId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_article_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_articles_success", constants.Fetch_article_success, articles),
	)
}

func (h *MobileArticleHandler) ShowArticleDetail(c fiber.Ctx) error {
	articleId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	article, resp_err := h.ArticleService.ShowArticleDetail(articleId, c.Locals("user_id").(int64))
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_article_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_article_success", constants.Fetch_article_success, article),
	)
}

// ToggleLike ចូលចិត្តអត្ថបទ ឬដកវាវិញ
func (h *MobileArticleHandler) ToggleLike(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	articleId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	liked, resp_err := h.ArticleService.ToggleLike(userId, articleId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Like_article_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("like_article_success", constants.Like_article_success, liked),
	)
}

func (h *MobileArticleHandler) CreateComment(c fiber.Ctx) error {
	var req CreateArticleCommentRequest
	v := utils.NewValidator()

	userId := c.Locals("user_id").(int64)
	articleId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	if err := req.bind(c, v); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, err),
		)
	}

	comment, resp_err := h.ArticleService.CreateComment(userId, articleId, req)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Comment_article_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("create_article_comment_success", constants.Comment_article_success, comment),
	)
}

func (h *MobileArticleHandler) ShowComments(c fiber.Ctx) error {
	articleId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	comments, resp_err := h.ArticleService.ShowComments(articleId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Comment_article_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_article_comments_success", constants.Comment_article_success, comments),
	)
}

func (h *MobileArticleHandler) DeleteComment(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	commentId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	if resp_err := h.ArticleService.DeleteComment(userId, commentId); resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Comment_article_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("delete_article_comment_success", constants.Comment_article_success, nil),
	)
}
