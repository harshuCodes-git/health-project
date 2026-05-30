package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joyita/backend/internal/middleware"
	"github.com/joyita/backend/internal/models"
	"github.com/joyita/backend/internal/services"
	"github.com/redis/go-redis/v9"
)

type NutritionHandler struct {
	svc *services.NutritionService
}

func NewNutritionHandler(db *pgxpool.Pool, rdb *redis.Client, apiKey string) *NutritionHandler {
	return &NutritionHandler{
		svc: services.NewNutritionService(db, rdb, apiKey),
	}
}

func (h *NutritionHandler) Recommend(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	goal := models.TDEEGoal(c.Query("goal", "maintain"))
	if goal != models.TDEEGoalMaintain && goal != models.TDEEGoalLose && goal != models.TDEEGoalGain {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "goal must be maintain, lose, or gain"})
	}

	rec, err := h.svc.GetRecommendation(c.Context(), userID.String(), goal)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(rec)
}
