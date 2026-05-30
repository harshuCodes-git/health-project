package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joyita/backend/internal/models"
	"github.com/redis/go-redis/v9"
)

type NutritionService struct {
	db          *pgxpool.Pool
	rdb         *redis.Client
	apiKey      string
	httpClient  *http.Client
}

func NewNutritionService(db *pgxpool.Pool, rdb *redis.Client, apiKey string) *NutritionService {
	return &NutritionService{
		db:     db,
		rdb:    rdb,
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 3 * time.Second,
		},
	}
}

func (s *NutritionService) GetRecommendation(ctx context.Context, userID string, goal models.TDEEGoal) (*models.NutritionRecommendation, error) {
	cacheKey := fmt.Sprintf("nutrition:%s:%s:%s", userID, time.Now().Format("2006-01-02"), goal)

	cached, err := s.rdb.Get(ctx, cacheKey).Result()
	if err == nil && cached != "" {
		var rec models.NutritionRecommendation
		if json.Unmarshal([]byte(cached), &rec) == nil {
			return &rec, nil
		}
	}

	calcService := NewCalculatorService(s.db)
	tdeeResp, err := calcService.CalculateTDEE(ctx, userID, goal)
	if err != nil {
		return nil, fmt.Errorf("calculate TDEE for nutrition: %w", err)
	}

	var dietaryRestrictions []string
	row := s.db.QueryRow(ctx, "SELECT dietary_restrictions FROM users WHERE id = $1", userID)
	var restrictions any
	if err := row.Scan(&restrictions); err == nil {
		if r, ok := restrictions.([]string); ok {
			dietaryRestrictions = r
		}
	}

	recipes, err := s.fetchRecipes(ctx, dietaryRestrictions)
	if err != nil {
		recipes = getDefaultRecipes()
	}

	rec := &models.NutritionRecommendation{
		Macros:  tdeeResp.Macros,
		Recipes: recipes,
	}

	recJSON, _ := json.Marshal(rec)
	s.rdb.Set(ctx, cacheKey, string(recJSON), 24*time.Hour)

	return rec, nil
}

type SpoonacularResult struct {
	Results []struct {
		ID        int      `json:"id"`
		Title     string   `json:"title"`
		Calories  int      `json:"calories"`
		ReadyIn   int      `json:"readyInMinutes"`
		Image     string   `json:"image"`
	} `json:"results"`
}

func (s *NutritionService) fetchRecipes(ctx context.Context, restrictions []string) ([]models.RecipeSummary, error) {
	if s.apiKey == "" {
		return nil, fmt.Errorf("no API key configured")
	}

	url := fmt.Sprintf("https://api.spoonacular.com/recipes/complexSearch?apiKey=%s&number=5&addRecipeInformation=true", s.apiKey)
	for _, r := range restrictions {
		url += fmt.Sprintf("&diet=%s", r)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch recipes: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var result SpoonacularResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	var recipes []models.RecipeSummary
	for _, r := range result.Results {
		recipes = append(recipes, models.RecipeSummary{
			Name:    r.Title,
			Kcal:    r.Calories,
			CookMin: r.ReadyIn,
		})
	}

	return recipes, nil
}

func getDefaultRecipes() []models.RecipeSummary {
	return []models.RecipeSummary{
		{Name: "Grilled Chicken Salad", Kcal: 350, Ingredients: []string{"chicken breast", "lettuce", "tomato"}, CookMin: 15},
		{Name: "Oatmeal with Berries", Kcal: 250, Ingredients: []string{"oats", "berries", "honey"}, CookMin: 10},
		{Name: "Salmon with Vegetables", Kcal: 450, Ingredients: []string{"salmon", "broccoli", "carrots"}, CookMin: 25},
	}
}
