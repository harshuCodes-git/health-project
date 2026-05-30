package handlers

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joyita/backend/internal/middleware"
	"github.com/joyita/backend/internal/services"
	"github.com/joyita/backend/internal/storage"
	"github.com/redis/go-redis/v9"
)

var allowedMIMETypes = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
}

type XRayHandler struct {
	svc   *services.XRayService
	store storage.Storage
}

func NewXRayHandler(db *pgxpool.Pool, rdb *redis.Client, store storage.Storage) *XRayHandler {
	return &XRayHandler{
		svc:   services.NewXRayService(db, rdb),
		store: store,
	}
}

func (h *XRayHandler) Upload(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing file"})
	}

	if file.Size > 10*1024*1024 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "file too large, max 10MB"})
	}

	f, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to open file"})
	}
	defer f.Close()

	mimeType, err := detectContentType(f)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "failed to detect file type"})
	}

	if !allowedMIMETypes[mimeType] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "only PNG and JPEG images are allowed"})
	}

	ext := ".jpg"
	if mimeType == "image/png" {
		ext = ".png"
	}
	filename := fmt.Sprintf("%s_%d%s", userID.String(), time.Now().UnixNano(), ext)

	storagePath, err := h.store.Save(filename, f)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to save file"})
	}

	job, err := h.svc.CreateJob(c.Context(), userID, storagePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create job"})
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"job_id": job.ID})
}

func (h *XRayHandler) GetStatus(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	jobID, err := uuid.Parse(c.Params("job_id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid job id"})
	}

	job, err := h.svc.GetJobStatus(c.Context(), jobID, userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "job not found"})
	}

	return c.JSON(job)
}

func detectContentType(reader io.ReadSeeker) (string, error) {
	buf := make([]byte, 512)
	if _, err := reader.Read(buf); err != nil {
		return "", err
	}
	if _, err := reader.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return http.DetectContentType(buf), nil
}
