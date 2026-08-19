package posts

import (
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"kaifinn-api/pkg/paging"
	"kaifinn-api/pkg/utils"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type MobilePostHandler struct {
	PostService PostService
}

func NewMobilePostHandler(db_pool *sqlx.DB) *MobilePostHandler {
	return &MobilePostHandler{
		PostService: NewPostServiceImpl(db_pool),
	}
}

func (h *MobilePostHandler) CreatePost(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	var req CreatePostRequest
	v := utils.NewValidator()

	if err := req.bind(c, v); err != nil {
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

func (h *MobilePostHandler) GetFeed(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	limit, cursor, parse_err := readPaging(c)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_cursor", constants.Invalid_request, parse_err),
		)
	}

	posts, resp_err := h.PostService.GetFeed(userId, limit, cursor)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("fetch_post_failed", constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_post_success", constants.Fetch_post_success, posts),
	)
}

func (h *MobilePostHandler) GetFollowingFeed(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	limit, cursor, parse_err := readPaging(c)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_cursor", constants.Invalid_request, parse_err),
		)
	}

	posts, resp_err := h.PostService.GetFollowingFeed(userId, limit, cursor)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("fetch_post_failed", constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_post_success", constants.Fetch_post_success, posts),
	)
}

func (h *MobilePostHandler) GetPostsByUser(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	authorId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	limit, cursor, page_err := readPaging(c)
	if page_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_cursor", constants.Invalid_request, page_err),
		)
	}

	posts, resp_err := h.PostService.GetPostsByUser(authorId, userId, limit, cursor)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_post_success", constants.Fetch_post_success, posts),
	)
}

func (h *MobilePostHandler) GetPostByID(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	post, resp_err := h.PostService.GetPostByID(postId, userId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_post_success", constants.Fetch_post_success, post),
	)
}

func (h *MobilePostHandler) DeletePost(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)
	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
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

func (h *MobilePostHandler) UpdatePost(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)
	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	var req UpdatePostRequest
	v := utils.NewValidator()

	if err := req.bind(c, v); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, err),
		)
	}

	post, resp_err := h.PostService.UpdatePost(postId, userId, req)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Update_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("update_post_success", constants.Update_post_success, post),
	)
}

// Page size for the feeds. 20 fills a phone screen twice over; 50 is the ceiling
// that keeps a caller from asking for the whole table, which is what paging is
// here to stop.
const (
	defaultPageSize = 20
	maxPageSize     = 50
)

func readPaging(c fiber.Ctx) (int, *paging.Cursor, error) {
	limit := paging.ParseLimit(c.Query("limit"), defaultPageSize, maxPageSize)
	cursor, err := paging.DecodeOptional(c.Query("before"))
	return limit, cursor, err
}
