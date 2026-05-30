package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joyita/backend/internal/middleware"
	"github.com/joyita/backend/internal/models"
	"github.com/joyita/backend/internal/services"
)

type CalculatorHandler struct {
	svc *services.CalculatorService
}

func NewCalculatorHandler(db *pgxpool.Pool) *CalculatorHandler {
	return &CalculatorHandler{
		svc: services.NewCalculatorService(db),
	}
}

func (h *CalculatorHandler) BMI(c *fiber.Ctx) error {
	weight, err := strconv.ParseFloat(c.Query("weight_kg"), 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid weight_kg"})
	}
	height, err := strconv.ParseFloat(c.Query("height_cm"), 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid height_cm"})
	}

	result := h.svc.CalculateBMI(weight, height)
	return c.JSON(result)
}

func (h *CalculatorHandler) BMR(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	result, err := h.svc.CalculateBMR(c.Context(), userID.String())
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(result)
}

func (h *CalculatorHandler) TDEE(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	goal := models.TDEEGoal(c.Query("goal", "maintain"))
	if goal != models.TDEEGoalMaintain && goal != models.TDEEGoalLose && goal != models.TDEEGoalGain {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "goal must be maintain, lose, or gain"})
	}

	result, err := h.svc.CalculateTDEE(c.Context(), userID.String(), goal)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(result)
}
