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

// Same list the web handler enforces. Uploads are served straight back by the
// static handler on /uploads, so the extension has to be one a browser will
// only ever render as media — an .html or .svg here would run as script on the
// API's origin. Video sits alongside the image types because a post carries
// both.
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

// Which of the allowed extensions is a clip rather than a picture. A video is
// expected to be large and is bounded by the router's body limit instead; a
// photo that size is a mistake, and every client already compresses before
// sending one.
var videoUploadExts = map[string]bool{
	".mp4":  true,
	".m4v":  true,
	".mov":  true,
	".webm": true,
}

// The largest still image the API accepts, matching kMaxImageMb in the mobile
// app and MAX_IMAGE_MB in the web composer. Enforced here as well as there
// because a client-side check is a courtesy to the user, not a control — the
// endpoint is reachable without one.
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
	if !allowedUploadExts[ext] {
		return c.Status(fiber.StatusBadRequest).JSON(
			response.NewResponseError("unsupported_file_type", constants.Invalid_request,
				fmt.Errorf("unsupported upload extension %q", ext)),
		)
	}

	if !videoUploadExts[ext] && file.Size > maxImageBytes {
		return c.Status(fiber.StatusRequestEntityTooLarge).JSON(
			response.NewResponseError("file_too_large", constants.Invalid_request,
				fmt.Errorf("image is %d bytes, over the %d byte limit", file.Size, maxImageBytes)),
		)
	}

	// unix seconds alone collides when a post uploads several files at once —
	// same name, concurrent writes to one path, a corrupted file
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
	
	// មិនមែន localhost — client លើឧបករណ៍ផ្សេងអានវាមិនឃើញ. PUBLIC_BASE_URL
	// ជាអាសយដ្ឋានដែល client មើលឃើញ, ធ្លាក់ទៅ localhost ពេលមិនបានកំណត់
	base := os.Getenv("PUBLIC_BASE_URL")
	if base == "" {
		base = "http://localhost:9000"
	}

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