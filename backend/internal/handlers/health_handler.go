package handlers

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joyita/backend/internal/middleware"
	"github.com/joyita/backend/internal/models"
	"github.com/joyita/backend/internal/services"
	"github.com/redis/go-redis/v9"
)

type HealthHandler struct {
	svc  *services.HealthService
	rdb  *redis.Client
}

func NewHealthHandler(db *pgxpool.Pool, rdb *redis.Client) *HealthHandler {
	return &HealthHandler{
		svc: services.NewHealthService(db),
		rdb: rdb,
	}
}

func validateLog(req *models.CreateHealthLogRequest) string {
	if req.WeightKg != nil && (*req.WeightKg < 20 || *req.WeightKg > 500) {
		return "weight must be between 20 and 500 kg"
	}
	if req.CaloriesKcal != nil && (*req.CaloriesKcal < 0 || *req.CaloriesKcal > 20000) {
		return "calories must be between 0 and 20000"
	}
	if req.WaterMl != nil && (*req.WaterMl < 0 || *req.WaterMl > 20000) {
		return "water must be between 0 and 20000 ml"
	}
	return ""
}

func (h *HealthHandler) CreateLog(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	var req models.CreateHealthLogRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if msg := validateLog(&req); msg != "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": msg})
	}

	log, err := h.svc.CreateLog(c.Context(), userID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	cachePrefix := "health_logs:" + userID.String()
	h.rdb.Del(c.Context(), cachePrefix+"*")

	return c.Status(fiber.StatusCreated).JSON(log)
}

func (h *HealthHandler) GetLogs(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	from := c.Query("from")
	to := c.Query("to")
	metrics := strings.Split(c.Query("metrics", ""), ",")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	size, _ := strconv.Atoi(c.Query("size", "20"))

	filter := &services.HealthLogFilter{
		From:    from,
		To:      to,
		Metrics: metrics,
		Page:    page,
		Size:    size,
	}

	result, err := h.svc.GetLogs(c.Context(), userID, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(result)
}

func (h *HealthHandler) UpdateLog(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	logID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid log id"})
	}

	var req map[string]any
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	log, err := h.svc.UpdateLog(c.Context(), logID, userID, req)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	cachePrefix := "health_logs:" + userID.String()
	h.rdb.Del(c.Context(), cachePrefix+"*")

	return c.JSON(log)
}

func (h *HealthHandler) DeleteLog(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	logID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid log id"})
	}

	if err := h.svc.DeleteLog(c.Context(), logID, userID); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	cachePrefix := "health_logs:" + userID.String()
	h.rdb.Del(c.Context(), cachePrefix+"*")

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *HealthHandler) GetChart(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	metric := c.Query("metric")
	granularity := c.Query("granularity", "day")
	from := c.Query("from")
	to := c.Query("to")

	if metric == "" || from == "" || to == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "metric, from, and to are required"})
	}

	cacheKey := "chart:" + userID.String() + ":" + metric + ":" + granularity + ":" + from + ":" + to

	cached, err := h.rdb.Get(c.Context(), cacheKey).Result()
	if err == nil {
		var data any
		if json.Unmarshal([]byte(cached), &data) == nil {
			return c.JSON(data)
		}
	}

	result, err := h.svc.GetChartData(c.Context(), userID, metric, granularity, from, to)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	dataJSON, _ := json.Marshal(result)
	h.rdb.Set(c.Context(), cacheKey, string(dataJSON), 60)

	return c.JSON(result)
}
