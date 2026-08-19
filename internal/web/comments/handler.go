package comments

import (
	// community package
	"strconv"
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"

	// internal
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"kaifinn-api/pkg/utils"
)

type WebCommentHandler struct{
	CommentService CommentService
}

func NewWebCommentHandler(db_pool *sqlx.DB) *WebCommentHandler{
	return &WebCommentHandler{
		CommentService: NewCommentServiceImpl(db_pool),
	}
}

func (h *WebCommentHandler) CreateComment(c fiber.Ctx) error {
	var req CreateCommentRequest
	v := utils.NewValidator()
	
	userId := c.Locals("user_id").(int64) // យក user id 
	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64) // យក postId តាម url parameter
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

	comment, resp_err := h.CommentService.CreateComment(userId, postId, req)
	if resp_err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Create_comment_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("create_comment_success", constants.Create_comment_success, comment),
	)
}

func (h *WebCommentHandler) ShowComment(c fiber.Ctx) error{
	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64) 
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	comments, resp_err := h.CommentService.ShowCommentInPost(postId)
	if resp_err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Show_comment_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_comments_success", constants.Show_comment_success, comments),
	)
}

func (h *WebCommentHandler) ShowReplies(c fiber.Ctx) error{
	commentId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64) // យក commentID តាម url parameter
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	replies, resp_err := h.CommentService.ShowReplies(commentId)
	if resp_err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Show_comment_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("show_replies_success", constants.Show_comment_success, replies),
	)
}

func (h *WebCommentHandler) UpdateComment(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	commentId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	var req UpdateCommentRequest
	v := utils.NewValidator()

	if err := req.bind(c, v); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, err),
		)
	}

	comment, resp_err := h.CommentService.UpdateComment(commentId, userId, req)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Update_comment_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("update_comment_success", constants.Update_comment_success, comment),
	)
}

func (h *WebCommentHandler) DeleteComment(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)
	commentId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64) // យក commentID តាម url parameter
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	resp_err := h.CommentService.DeleteComment(commentId, userId)
	if resp_err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Delete_comment_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("Delete_comment_success", constants.Delete_comment_success, nil),
	)
}