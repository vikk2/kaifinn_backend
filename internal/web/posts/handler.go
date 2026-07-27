package posts

import (
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"kaifinn-api/pkg/utils"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type WebPostHandler struct{
	PostService PostService
}

func NewWebPostHandler(db_pool *sqlx.DB) *WebPostHandler{
	return &WebPostHandler{
		PostService: NewPostServiceImpl(db_pool),
	}
}

func (h *WebPostHandler) CreatePost(c fiber.Ctx) error{
	userId := c.Locals("user_id").(int64) 

	var req CreatePostRequest
	v := utils.NewValidator()

	if err := req.bind(c, v); err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, err),
		)
	}

	post, resp_err := h.PostService.CreatePost(userId, req)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("create_post_failed", constants.Create_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("create_post_success", constants.Create_post_success, post),
	)
} 

func (h *WebPostHandler) GetFeed(c fiber.Ctx) error{
	userId := c.Locals("user_id").(int64) 

	posts, resp_err := h.PostService.GetFeed(userId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("fetch_post_failed", constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_post_success", constants.Fetch_post_success, posts),
	)
}

func (h *WebPostHandler) GetPostsByUser(c fiber.Ctx) error{
	userId := c.Locals("user_id").(int64)

	authorId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	posts, resp_err := h.PostService.GetPostsByUser(authorId, userId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_post_success", constants.Fetch_post_success, posts),
	)
}

func (h *WebPostHandler) GetPostByID(c fiber.Ctx) error{
	userId := c.Locals("user_id").(int64)

	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	post, resp_err := h.PostService.GetPostByID(int64(postId), userId)
	if resp_err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_post_success", constants.Fetch_post_success, post),
	)
}

func (h *WebPostHandler) DeletePost(c fiber.Ctx) error{
	userId := c.Locals("user_id").(int64)
	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	resp_err := h.PostService.DeletePost(postId, userId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Delete_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("delete_success", constants.Delete_post_success, nil),
	)
}