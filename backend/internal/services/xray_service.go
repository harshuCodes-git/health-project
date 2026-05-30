package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joyita/backend/internal/models"
	"github.com/redis/go-redis/v9"
)

type XRayService struct {
	db  *pgxpool.Pool
	rdb *redis.Client
}

func NewXRayService(db *pgxpool.Pool, rdb *redis.Client) *XRayService {
	return &XRayService{db: db, rdb: rdb}
}

func (s *XRayService) CreateJob(ctx context.Context, userID uuid.UUID, storagePath string) (*models.XRayJob, error) {
	job := &models.XRayJob{
		UserID:      userID,
		StoragePath: storagePath,
		Status:      "queued",
	}

	err := s.db.QueryRow(ctx,
		`INSERT INTO xray_jobs (user_id, storage_path, status)
		 VALUES ($1, $2, 'queued')
		 RETURNING id, created_at`,
		userID, storagePath,
	).Scan(&job.ID, &job.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("create xray job: %w", err)
	}

	jobData, _ := json.Marshal(map[string]any{
		"job_id":       job.ID.String(),
		"storage_path": storagePath,
	})

	if err := s.rdb.LPush(ctx, "xray:queue", string(jobData)).Err(); err != nil {
		return nil, fmt.Errorf("push to queue: %w", err)
	}

	return job, nil
}

func (s *XRayService) GetJobStatus(ctx context.Context, jobID uuid.UUID, userID uuid.UUID) (*models.XRayJob, error) {
	var job models.XRayJob
	var findings, boxes []byte
	var confidence *float64

	err := s.db.QueryRow(ctx,
		`SELECT id, user_id, storage_path, status, findings, bounding_boxes, confidence, error_msg, created_at, completed_at
		 FROM xray_jobs WHERE id = $1 AND user_id = $2`,
		jobID, userID,
	).Scan(&job.ID, &job.UserID, &job.StoragePath, &job.Status, &findings, &boxes, &confidence, &job.ErrorMsg, &job.CreatedAt, &job.CompletedAt)

	if err != nil {
		return nil, fmt.Errorf("get job: %w", err)
	}

	if len(findings) > 0 {
		json.Unmarshal(findings, &job.Findings)
	}
	if len(boxes) > 0 {
		json.Unmarshal(boxes, &job.BoundingBoxes)
	}
	if confidence != nil {
		job.Confidence = *confidence
	}

	return &job, nil
}

func (s *XRayService) ProcessJob(ctx context.Context, jobID uuid.UUID) error {
	jobData, _ := json.Marshal(map[string]any{
		"job_id": jobID.String(),
	})

	return s.rdb.LPush(ctx, "xray:queue", string(jobData)).Err()
}

type XRayResult struct {
	Findings      map[string]any   `json:"findings"`
	BoundingBoxes []map[string]any `json:"bounding_boxes"`
	Confidence    float64          `json:"confidence"`
}

func MockAIInference() *XRayResult {
	time.Sleep(2 * time.Second)

	return &XRayResult{
		Findings: map[string]any{
			"observation": "No acute cardiopulmonary abnormality detected",
			"impression":  "Normal chest radiograph",
			"details":     "Clear lung fields, normal cardiac silhouette, no pleural effusion",
		},
		BoundingBoxes: []map[string]any{
			{"label": "left_lung", "x": 0.1, "y": 0.2, "width": 0.35, "height": 0.6, "confidence": 0.95},
			{"label": "right_lung", "x": 0.55, "y": 0.2, "width": 0.35, "height": 0.6, "confidence": 0.94},
			{"label": "heart", "x": 0.35, "y": 0.35, "width": 0.3, "height": 0.3, "confidence": 0.89},
		},
		Confidence: 0.92,
	}
}
