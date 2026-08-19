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

type WebPostHandler struct {
	PostService PostService
}

func NewWebPostHandler(db_pool *sqlx.DB) *WebPostHandler {
	return &WebPostHandler{
		PostService: NewPostServiceImpl(db_pool),
	}
}

func (h *WebPostHandler) CreatePost(c fiber.Ctx) error {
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

func (h *WebPostHandler) GetFeed(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	limit, cursor, parse_err := readPaging(c)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_cursor", constants.Invalid_request, parse_err),
		)
	}

	posts, resp_err := h.PostService.GetFeed(userId, c.Query("tag"), limit, cursor)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("fetch_post_failed", constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_post_success", constants.Fetch_post_success, posts),
	)
}

// GetFollowingFeed គឺជា tab "Following" — post របស់អ្នកដែលអ្នកតាមដានតែប៉ុណ្ណោះ
func (h *WebPostHandler) GetFollowingFeed(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	limit, cursor, parse_err := readPaging(c)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_cursor", constants.Invalid_request, parse_err),
		)
	}

	posts, resp_err := h.PostService.GetFollowingFeed(userId, c.Query("tag"), limit, cursor)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("fetch_post_failed", constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_post_success", constants.Fetch_post_success, posts),
	)
}

func (h *WebPostHandler) GetPostsByUser(c fiber.Ctx) error {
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

func (h *WebPostHandler) GetPostByID(c fiber.Ctx) error {
	userId := c.Locals("user_id").(int64)

	postId, parse_err := strconv.ParseInt(c.Params("id"), 10, 64)
	if parse_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("invalid_request", constants.Invalid_request, parse_err),
		)
	}

	post, resp_err := h.PostService.GetPostByID(int64(postId), userId)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_post_success", constants.Fetch_post_success, post),
	)
}

func (h *WebPostHandler) DeletePost(c fiber.Ctx) error {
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

func (h *WebPostHandler) UpdatePost(c fiber.Ctx) error {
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

// readPaging pulls ?limit= and ?before= off a feed request.
//
// A bad limit falls back to the default — there is an obvious right answer and
// the caller gets a page either way. A bad cursor does NOT: quietly restarting
// from the top would look, to whoever is reading the feed, exactly like the
// repeated-posts bug keyset paging exists to prevent.
func readPaging(c fiber.Ctx) (int, *paging.Cursor, error) {
	limit := paging.ParseLimit(c.Query("limit"), defaultPageSize, maxPageSize)
	cursor, err := paging.DecodeOptional(c.Query("before"))
	return limit, cursor, err
}

// Suggestions for the composer's location field. Not paged: a picker shows a
// short list, and anything past it is answered by typing more rather than by
// scrolling.
func (h *WebPostHandler) SearchLocations(c fiber.Ctx) error {
	const defaultLimit, maxLimit = 8, 25

	limit := defaultLimit
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	locations, resp_err := h.PostService.SearchLocations(c.Query("q"), limit)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_locations_success", constants.Fetch_post_success, locations),
	)
}

// The tags carried by the most posts, for the feed's topic bar and the sidebar
// leaderboard. Not paged, for the same reason the location picker is not: these
// are the top few by definition.
func (h *WebPostHandler) TrendingTags(c fiber.Ctx) error {
	const defaultLimit, maxLimit = 10, 50

	limit := defaultLimit
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	tags, resp_err := h.PostService.TrendingTags(limit)
	if resp_err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError(resp_err.MessageID, constants.Fetch_post_failed, resp_err.Err),
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("fetch_trending_success", constants.Fetch_post_success, tags),
	)
}
