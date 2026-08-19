package upload

import (
	"fmt"
	"os"
	"kaifinn-api/pkg/constants"
	"kaifinn-api/pkg/http/response"
	"kaifinn-api/pkg/logs"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)


var allowedUploadExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
	".heic": true,
	".mp4":  true,
	".m4v":  true,
	".mov":  true,
	".webm": true,
}

var videoUploadExts = map[string]bool{
	".mp4":  true,
	".m4v":  true,
	".mov":  true,
	".webm": true,
}

const maxImageBytes = 10 * 1024 * 1024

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

	ext := strings.ToLower(filepath.Ext(file.Filename))
	// check against allowedUploadExts
	if !allowedUploadExts[ext] {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("unsupported_file_type", constants.Invalid_request,
				fmt.Errorf("unsupported upload extension %q", ext)),
		)
	}

	// check against videoUploadExts and maxImageBytes
	if !videoUploadExts[ext] && file.Size > maxImageBytes {
		return c.Status(fiber.StatusRequestEntityTooLarge).JSON(
			response.NewResponseError("file_too_large", constants.Invalid_request,
				fmt.Errorf("image is %d bytes, over the %d byte limit", file.Size, maxImageBytes)),
		)
	}

	filename := fmt.Sprintf("%d_%s%s", time.Now().Unix(), uuid.NewString(), ext)
	savePath := fmt.Sprintf("./uploads/%s/%s", folder, filename)

	// SaveFile will not create the folder, and a folder that has never been
	// written to does not exist — a new kind of upload would otherwise fail with
	// "no such file or directory" until someone made it by hand, on every
	// machine and every deploy.
	if err := os.MkdirAll(filepath.Dir(savePath), 0o755); err != nil {
		logs.NewCustomLog("UPLOAD_002", fmt.Sprintf("failed to create upload folder for %s: %v", savePath, err), "error")
		return c.Status(fiber.StatusInternalServerError).JSON(
			response.NewResponseError("upload_failed", constants.Upload_image_failed, err),
		)
	}

	if err := c.SaveFile(file, savePath); err != nil {
		logs.NewCustomLog("UPLOAD_001", fmt.Sprintf("failed to save upload to %s: %v", savePath, err), "error")
		return c.Status(fiber.StatusInternalServerError).JSON(
			response.NewResponseError("upload_failed", constants.Upload_image_failed, err),
		)
	}
	
	base := os.Getenv("PUBLIC_BASE_URL")
	if base == "" {
		base = "http://localhost:9000"
	}

	// build url as base/uploads/folder/filename
	url := fmt.Sprintf("%s/uploads/%s/%s", base, folder, filename)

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

func (h *UploadHandler) UploadArticleImage(c fiber.Ctx) error{
	return h.UploadImage(c, "articles")
}