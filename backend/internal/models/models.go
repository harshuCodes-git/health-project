package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                 uuid.UUID       `json:"id"`
	Email              string          `json:"email"`
	Username           string          `json:"username"`
	PasswordHash       string          `json:"-"`
	Age                *int            `json:"age,omitempty"`
	Gender             *string         `json:"gender,omitempty"`
	HeightCm           *float64        `json:"height_cm,omitempty"`
	WeightKg           *float64        `json:"weight_kg,omitempty"`
	ActivityLevel      *string         `json:"activity_level,omitempty"`
	MedicalHistory     map[string]any  `json:"medical_history,omitempty"`
	BMRCache           float64         `json:"bmr_cache,omitempty"`
	DietaryRestrictions []string       `json:"dietary_restrictions,omitempty"`
	CreatedAt          time.Time       `json:"created_at"`
}

type HealthLog struct {
	ID            uuid.UUID              `json:"id"`
	UserID        uuid.UUID              `json:"user_id"`
	LogDate       string                 `json:"log_date"`
	WeightKg      *float64               `json:"weight_kg,omitempty"`
	CaloriesKcal  *int                   `json:"calories_kcal,omitempty"`
	WaterMl       *int                   `json:"water_ml,omitempty"`
	SleepHr       *float64               `json:"sleep_hr,omitempty"`
	CustomMetrics map[string]any         `json:"custom_metrics,omitempty"`
	CreatedAt     time.Time              `json:"created_at"`
}

type XRayJob struct {
	ID            uuid.UUID              `json:"id"`
	UserID        uuid.UUID              `json:"user_id"`
	StoragePath   string                 `json:"storage_path"`
	Status        string                 `json:"status"`
	Findings      map[string]any         `json:"findings,omitempty"`
	BoundingBoxes []map[string]any       `json:"bounding_boxes,omitempty"`
	Confidence    float64                `json:"confidence"`
	ErrorMsg      *string                `json:"error_msg,omitempty"`
	CreatedAt     time.Time              `json:"created_at"`
	CompletedAt   *time.Time             `json:"completed_at,omitempty"`
}

type RefreshToken struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	TokenHash string    `json:"token_hash"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Username string `json:"username" validate:"required,min=3,max=100"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UpdateProfileRequest struct {
	Age                 *int            `json:"age,omitempty"`
	Gender              *string         `json:"gender,omitempty"`
	HeightCm            *float64        `json:"height_cm,omitempty"`
	WeightKg            *float64        `json:"weight_kg,omitempty"`
	ActivityLevel       *string         `json:"activity_level,omitempty"`
	MedicalHistory      map[string]any  `json:"medical_history,omitempty"`
	DietaryRestrictions []string        `json:"dietary_restrictions,omitempty"`
}

type CreateHealthLogRequest struct {
	LogDate       string         `json:"log_date" validate:"required"`
	WeightKg      *float64       `json:"weight_kg,omitempty"`
	CaloriesKcal  *int           `json:"calories_kcal,omitempty"`
	WaterMl       *int           `json:"water_ml,omitempty"`
	SleepHr       *float64       `json:"sleep_hr,omitempty"`
	CustomMetrics map[string]any `json:"custom_metrics,omitempty"`
}

type ChartRequest struct {
	Metric      string `json:"metric"`
	Granularity string `json:"granularity"`
	From        string `json:"from"`
	To          string `json:"to"`
}

type BMIResponse struct {
	BMI      float64 `json:"bmi"`
	Category string  `json:"category"`
}

type BMRResponse struct {
	BMR float64 `json:"bmr"`
}

type TDEEGoal string

const (
	TDEEGoalMaintain TDEEGoal = "maintain"
	TDEEGoalLose     TDEEGoal = "lose"
	TDEEGoalGain     TDEEGoal = "gain"
)

type TDEResponse struct {
	TDEE   float64 `json:"tdee"`
	Macros TD      `json:"macros"`
}

type TD struct {
	CarbsG   float64 `json:"carbs_g"`
	ProteinG float64 `json:"protein_g"`
	FatG     float64 `json:"fat_g"`
}

type NutritionRecommendation struct {
	Macros  TD                `json:"macros"`
	Recipes []RecipeSummary   `json:"recipes"`
}

type RecipeSummary struct {
	Name        string   `json:"name"`
	Kcal        int      `json:"kcal"`
	Ingredients []string `json:"ingredients"`
	CookMin     int      `json:"cook_min"`
}

type PaginatedResponse struct {
	Data       any    `json:"data"`
	Total      int    `json:"total"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	Aggregates any    `json:"aggregates,omitempty"`
}
