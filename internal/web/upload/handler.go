package upload

import (
	"fmt"
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type UploadHandler struct{
}

func NewUploadHandler() *UploadHandler{
	return &UploadHandler{}
}

func (h *UploadHandler) UploadImage(c fiber.Ctx, folder string) error{
	file, err := c.FormFile("file")

	if err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("no_file_provided", constants.Invalid_request, err),
		)
	}

	// unix seconds alone collides when a post uploads several images at once —
	// same name, concurrent writes to one path, corrupted file
	ext := strings.ToLower(filepath.Ext(file.Filename))
	filename := fmt.Sprintf("%d_%s%s", time.Now().Unix(), uuid.NewString(), ext)
	savePath := fmt.Sprintf("./uploads/%s/%s", folder, filename)

	if err := c.SaveFile(file, savePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(
			response.NewResponseError("upload_failed", constants.Upload_image_failed, err),
		)
	}
	
	url := fmt.Sprintf("http://localhost:9000/uploads/%s/%s", folder, filename)

	return c.Status(fiber.StatusOK).JSON(
		response.NewResponse("upload_success", constants.Upload_image_success, fiber.Map{
			"url": url,
		}),
	)
}

func (h *UploadHandler) UploadAvatar(c fiber.Ctx) error{
	return h.UploadImage(c, "avatars")
}

func (h *UploadHandler) UploadPostImage(c fiber.Ctx) error{
	return h.UploadImage(c, "posts")
}