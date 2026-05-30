package handlers

import (
	"encoding/json"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joyita/backend/internal/middleware"
	"github.com/joyita/backend/internal/models"
)

type UserHandler struct {
	db *pgxpool.Pool
}

func NewUserHandler(db *pgxpool.Pool) *UserHandler {
	return &UserHandler{db: db}
}

func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	var user models.User
	var age *int
	var gender, activityLevel *string
	var height, weight *float64
	var medical []byte
	var restrictions []string

	err := h.db.QueryRow(c.Context(),
		`SELECT id, email, username, age, gender, height_cm, weight_kg, activity_level, medical_history, bmr_cache, dietary_restrictions, created_at
		 FROM users WHERE id = $1`, userID.String(),
	).Scan(&user.ID, &user.Email, &user.Username, &age, &gender, &height, &weight, &activityLevel, &medical, &user.BMRCache, &restrictions, &user.CreatedAt)

	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	user.Age = age
	user.Gender = gender
	user.HeightCm = height
	user.WeightKg = weight
	user.ActivityLevel = activityLevel

	if len(medical) > 0 {
		json.Unmarshal(medical, &user.MedicalHistory)
	}

	user.DietaryRestrictions = restrictions

	return c.JSON(user)
}

func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	var req models.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	query := "UPDATE users SET "
	args := []any{}
	argIdx := 1

	if req.Age != nil {
		query += fmt.Sprintf("age = $%d, ", argIdx)
		args = append(args, *req.Age)
		argIdx++
	}
	if req.Gender != nil {
		query += fmt.Sprintf("gender = $%d, ", argIdx)
		args = append(args, *req.Gender)
		argIdx++
	}
	if req.HeightCm != nil {
		query += fmt.Sprintf("height_cm = $%d, ", argIdx)
		args = append(args, *req.HeightCm)
		argIdx++
	}
	if req.WeightKg != nil {
		query += fmt.Sprintf("weight_kg = $%d, ", argIdx)
		args = append(args, *req.WeightKg)
		argIdx++
	}
	if req.ActivityLevel != nil {
		query += fmt.Sprintf("activity_level = $%d, ", argIdx)
		args = append(args, *req.ActivityLevel)
		argIdx++
	}
	if req.MedicalHistory != nil {
		medicalJSON, _ := json.Marshal(req.MedicalHistory)
		query += fmt.Sprintf("medical_history = $%d, ", argIdx)
		args = append(args, string(medicalJSON))
		argIdx++
	}
	if req.DietaryRestrictions != nil {
		query += fmt.Sprintf("dietary_restrictions = $%d, ", argIdx)
		args = append(args, req.DietaryRestrictions)
		argIdx++
	}

	if argIdx == 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "no fields to update"})
	}

	query += "bmr_cache = 0 WHERE id = $" + fmt.Sprintf("%d", argIdx)
	args = append(args, userID)

	_, err := h.db.Exec(c.Context(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update profile"})
	}

	return c.JSON(fiber.Map{"message": "profile updated"})
}
