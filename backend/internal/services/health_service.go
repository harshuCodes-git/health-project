package services

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joyita/backend/internal/models"
)

type HealthService struct {
	db *pgxpool.Pool
}

func NewHealthService(db *pgxpool.Pool) *HealthService {
	return &HealthService{db: db}
}

func (s *HealthService) CreateLog(ctx context.Context, userID uuid.UUID, req *models.CreateHealthLogRequest) (*models.HealthLog, error) {
	log := &models.HealthLog{
		UserID:        userID,
		LogDate:       req.LogDate,
		WeightKg:      req.WeightKg,
		CaloriesKcal:  req.CaloriesKcal,
		WaterMl:       req.WaterMl,
		SleepHr:       req.SleepHr,
		CustomMetrics: req.CustomMetrics,
	}

	err := s.db.QueryRow(ctx,
		`INSERT INTO health_logs (user_id, log_date, weight_kg, calories_kcal, water_ml, sleep_hr, custom_metrics)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		userID, req.LogDate, req.WeightKg, req.CaloriesKcal, req.WaterMl, req.SleepHr, req.CustomMetrics,
	).Scan(&log.ID, &log.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("insert health log: %w", err)
	}

	return log, nil
}

type HealthLogFilter struct {
	From    string
	To      string
	Metrics []string
	Page    int
	Size    int
}

type HealthLogsResult struct {
	Logs       []models.HealthLog `json:"logs"`
	Total      int                `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	Aggregates map[string]any     `json:"aggregates,omitempty"`
}

func (s *HealthService) GetLogs(ctx context.Context, userID uuid.UUID, filter *HealthLogFilter) (*HealthLogsResult, error) {
	where := "WHERE user_id = $1"
	args := []any{userID}
	argIdx := 2

	if filter.From != "" {
		where += fmt.Sprintf(" AND log_date >= $%d", argIdx)
		args = append(args, filter.From)
		argIdx++
	}
	if filter.To != "" {
		where += fmt.Sprintf(" AND log_date <= $%d", argIdx)
		args = append(args, filter.To)
		argIdx++
	}

	countQuery := "SELECT COUNT(*) FROM health_logs " + where
	var total int
	if err := s.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count health logs: %w", err)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}
	offset := (filter.Page - 1) * filter.Size

	query := fmt.Sprintf(`SELECT id, user_id, log_date, weight_kg, calories_kcal, water_ml, sleep_hr, custom_metrics, created_at
		FROM health_logs %s ORDER BY log_date DESC LIMIT $%d OFFSET $%d`, where, argIdx, argIdx+1)
	args = append(args, filter.Size, offset)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query health logs: %w", err)
	}
	defer rows.Close()

	var logs []models.HealthLog
	for rows.Next() {
		var l models.HealthLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.LogDate, &l.WeightKg, &l.CaloriesKcal, &l.WaterMl, &l.SleepHr, &l.CustomMetrics, &l.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan health log: %w", err)
		}
		logs = append(logs, l)
	}

	aggregates := s.calcAggregates(ctx, userID, filter.From, filter.To)

	return &HealthLogsResult{
		Logs:       logs,
		Total:      total,
		Page:       filter.Page,
		PageSize:   filter.Size,
		Aggregates: aggregates,
	}, nil
}

func (s *HealthService) calcAggregates(ctx context.Context, userID uuid.UUID, from, to string) map[string]any {
	where := "WHERE user_id = $1"
	args := []any{userID}
	argIdx := 2

	if from != "" {
		where += fmt.Sprintf(" AND log_date >= $%d", argIdx)
		args = append(args, from)
		argIdx++
	}
	if to != "" {
		where += fmt.Sprintf(" AND log_date <= $%d", argIdx)
		args = append(args, to)
		argIdx++
	}

	query := fmt.Sprintf(`SELECT
		AVG(weight_kg)::FLOAT as avg_weight,
		MIN(weight_kg)::FLOAT as min_weight,
		MAX(weight_kg)::FLOAT as max_weight,
		AVG(calories_kcal)::FLOAT as avg_calories,
		MIN(calories_kcal)::FLOAT as min_calories,
		MAX(calories_kcal)::FLOAT as max_calories,
		AVG(water_ml)::FLOAT as avg_water,
		MIN(water_ml)::FLOAT as min_water,
		MAX(water_ml)::FLOAT as max_water,
		AVG(sleep_hr)::FLOAT as avg_sleep,
		MIN(sleep_hr)::FLOAT as min_sleep,
		MAX(sleep_hr)::FLOAT as max_sleep
		FROM health_logs %s`, where)

	row := s.db.QueryRow(ctx, query, args...)
	var avgW, minW, maxW, avgC, minC, maxC, avgWa, minWa, maxWa, avgS, minS, maxS *float64
	row.Scan(&avgW, &minW, &maxW, &avgC, &minC, &maxC, &avgWa, &minWa, &maxWa, &avgS, &minS, &maxS)

	return map[string]any{
		"weight_kg": map[string]any{
			"avg": ifNil(avgW), "min": ifNil(minW), "max": ifNil(maxW),
		},
		"calories_kcal": map[string]any{
			"avg": ifNil(avgC), "min": ifNil(minC), "max": ifNil(maxC),
		},
		"water_ml": map[string]any{
			"avg": ifNil(avgWa), "min": ifNil(minWa), "max": ifNil(maxWa),
		},
		"sleep_hr": map[string]any{
			"avg": ifNil(avgS), "min": ifNil(minS), "max": ifNil(maxS),
		},
	}
}

func ifNil(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

func (s *HealthService) UpdateLog(ctx context.Context, logID uuid.UUID, userID uuid.UUID, req map[string]any) (*models.HealthLog, error) {
	setClause := ""
	args := []any{}
	argIdx := 1

	for field, value := range req {
		if field == "custom_metrics" || field == "log_date" {
			continue
		}
		if setClause != "" {
			setClause += ", "
		}
		setClause += fmt.Sprintf("%s = $%d", field, argIdx)
		args = append(args, value)
		argIdx++
	}

	if setClause == "" {
		return nil, fmt.Errorf("no fields to update")
	}

	args = append(args, logID, userID)
	query := fmt.Sprintf(`UPDATE health_logs SET %s WHERE id = $%d AND user_id = $%d
		RETURNING id, user_id, log_date, weight_kg, calories_kcal, water_ml, sleep_hr, custom_metrics, created_at`,
		setClause, argIdx, argIdx+1)

	var log models.HealthLog
	err := s.db.QueryRow(ctx, query, args...).Scan(
		&log.ID, &log.UserID, &log.LogDate, &log.WeightKg, &log.CaloriesKcal,
		&log.WaterMl, &log.SleepHr, &log.CustomMetrics, &log.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("health log not found or not owned")
		}
		return nil, fmt.Errorf("update health log: %w", err)
	}

	return &log, nil
}

func (s *HealthService) DeleteLog(ctx context.Context, logID uuid.UUID, userID uuid.UUID) error {
	tag, err := s.db.Exec(ctx,
		"DELETE FROM health_logs WHERE id = $1 AND user_id = $2",
		logID, userID,
	)
	if err != nil {
		return fmt.Errorf("delete health log: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("health log not found or not owned")
	}
	return nil
}

func (s *HealthService) GetChartData(ctx context.Context, userID uuid.UUID, metric string, granularity string, from, to string) (*models.PaginatedResponse, error) {
	interval := "day"
	switch granularity {
	case "week":
		interval = "week"
	case "month":
		interval = "month"
	}

	query := fmt.Sprintf(`SELECT
		date_trunc('%s', log_date) AS period,
		AVG(%s)::FLOAT AS value
		FROM health_logs
		WHERE user_id = $1 AND log_date >= $2 AND log_date <= $3 AND %s IS NOT NULL
		GROUP BY period
		ORDER BY period`, interval, metric, metric)

	rows, err := s.db.Query(ctx, query, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("chart query: %w", err)
	}
	defer rows.Close()

	var labels []string
	var values []float64
	for rows.Next() {
		var period time.Time
		var value float64
		if err := rows.Scan(&period, &value); err != nil {
			return nil, fmt.Errorf("scan chart row: %w", err)
		}
		labels = append(labels, period.Format("2006-01-02"))
		values = append(values, math.Round(value*100)/100)
	}

	return &models.PaginatedResponse{
		Data: map[string]any{
			"labels": labels,
			"datasets": []map[string]any{
				{"metric": metric, "values": values},
			},
		},
	}, nil
}
