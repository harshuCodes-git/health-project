package services

import (
	"context"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joyita/backend/internal/models"
)

type CalculatorService struct {
	db *pgxpool.Pool
}

func NewCalculatorService(db *pgxpool.Pool) *CalculatorService {
	return &CalculatorService{db: db}
}

func (s *CalculatorService) CalculateBMI(weightKg, heightCm float64) *models.BMIResponse {
	if heightCm <= 0 || weightKg <= 0 {
		return &models.BMIResponse{BMI: 0, Category: "invalid"}
	}
	heightM := heightCm / 100
	bmi := weightKg / (heightM * heightM)
	bmi = math.Round(bmi*100) / 100

	category := ""
	switch {
	case bmi < 18.5:
		category = "Underweight"
	case bmi < 25:
		category = "Normal"
	case bmi < 30:
		category = "Overweight"
	default:
		category = "Obese"
	}

	return &models.BMIResponse{BMI: bmi, Category: category}
}

func (s *CalculatorService) CalculateBMR(ctx context.Context, userID string) (*models.BMRResponse, error) {
	var age int
	var gender string
	var weight, height float64
	var bmrCache float64

	err := s.db.QueryRow(ctx,
		`SELECT age, gender, weight_kg, height_cm, bmr_cache FROM users WHERE id = $1`,
		userID,
	).Scan(&age, &gender, &weight, &height, &bmrCache)

	if err != nil {
		return nil, fmt.Errorf("get user for BMR: %w", err)
	}

	if bmrCache > 0 {
		return &models.BMRResponse{BMR: bmrCache}, nil
	}

	bmr := mifflinStJeor(weight, height, float64(age), gender)
	bmr = math.Round(bmr*100) / 100

	_, err = s.db.Exec(ctx, "UPDATE users SET bmr_cache = $1 WHERE id = $2", bmr, userID)
	if err != nil {
		return nil, fmt.Errorf("cache BMR: %w", err)
	}

	return &models.BMRResponse{BMR: bmr}, nil
}

func (s *CalculatorService) CalculateTDEE(ctx context.Context, userID string, goal models.TDEEGoal) (*models.TDEResponse, error) {
	bmrResp, err := s.CalculateBMR(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get BMR for TDEE: %w", err)
	}

	var activityLevel string
	err = s.db.QueryRow(ctx, "SELECT activity_level FROM users WHERE id = $1", userID).Scan(&activityLevel)
	if err != nil {
		return nil, fmt.Errorf("get activity level: %w", err)
	}

	multiplier := activityMultiplier(activityLevel)
	tdee := bmrResp.BMR * multiplier

	var goalMultiplier float64
	switch goal {
	case models.TDEEGoalLose:
		goalMultiplier = 0.8
	case models.TDEEGoalGain:
		goalMultiplier = 1.15
	default:
		goalMultiplier = 1.0
	}

	adjustedTDEE := tdee * goalMultiplier
	macros := calculateMacros(adjustedTDEE)

	return &models.TDEResponse{
		TDEE:   math.Round(adjustedTDEE*100) / 100,
		Macros: *macros,
	}, nil
}

func mifflinStJeor(weight, height, age float64, gender string) float64 {
	if gender == "male" {
		return (10 * weight) + (6.25 * height) - (5 * age) + 5
	}
	return (10 * weight) + (6.25 * height) - (5 * age) - 161
}

func activityMultiplier(level string) float64 {
	switch level {
	case "sedentary":
		return 1.2
	case "light":
		return 1.375
	case "moderate":
		return 1.55
	case "active":
		return 1.725
	case "very_active":
		return 1.9
	default:
		return 1.2
	}
}

func calculateMacros(calories float64) *models.TD {
	return &models.TD{
		CarbsG:   math.Round(calories*0.5/4*100) / 100,
		ProteinG: math.Round(calories*0.25/4*100) / 100,
		FatG:     math.Round(calories*0.25/9*100) / 100,
	}
}
