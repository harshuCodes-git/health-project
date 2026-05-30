package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

type QueueJob struct {
	JobID       string `json:"job_id"`
	StoragePath string `json:"storage_path"`
}

type AIResult struct {
	Findings      map[string]any   `json:"findings"`
	BoundingBoxes []map[string]any `json:"bounding_boxes"`
	Confidence    float64          `json:"confidence"`
}

func main() {
	godotenv.Load()
	godotenv.Load("../.env")

	databaseURL := os.Getenv("DATABASE_URL")
	redisURL := os.Getenv("REDIS_URL")
	aiModelURL := os.Getenv("AI_MODEL_URL")

	if aiModelURL == "" {
		aiModelURL = "http://localhost:5000/predict"
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: redisURL,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer rdb.Close()

	log.Printf("Worker started. AI model URL: %s", aiModelURL)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down worker...")
		cancel()
	}()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			result, err := rdb.BRPop(ctx, 5*time.Second, "xray:queue").Result()
			if err != nil {
				continue
			}

			if len(result) < 2 {
				continue
			}

			jobData := result[1]
			var job QueueJob
			if err := json.Unmarshal([]byte(jobData), &job); err != nil {
				log.Printf("Failed to parse job: %v", err)
				continue
			}

			log.Printf("Processing job: %s", job.JobID)
			processJob(ctx, db, job, aiModelURL)
		}
	}
}

func processJob(ctx context.Context, db *pgxpool.Pool, job QueueJob, aiModelURL string) {
	jobID, err := uuid.Parse(job.JobID)
	if err != nil {
		log.Printf("Invalid job ID: %s", job.JobID)
		return
	}

	updateStatus(ctx, db, jobID, "processing", nil, nil, 0, "")

	resultChan := make(chan AIResult)
	errChan := make(chan error)

	go func() {
		result, err := callAIModel(aiModelURL, job.StoragePath)
		if err != nil {
			errChan <- err
			return
		}
		resultChan <- *result
	}()

	select {
	case result := <-resultChan:
		updateStatus(ctx, db, jobID, "done", &result.Findings, &result.BoundingBoxes, result.Confidence, "")
		log.Printf("Job %s completed successfully", job.JobID)

	case err := <-errChan:
		errMsg := err.Error()
		updateStatus(ctx, db, jobID, "failed", nil, nil, 0, errMsg)
		log.Printf("Job %s failed: %v", job.JobID, err)

	case <-time.After(5 * time.Second):
		updateStatus(ctx, db, jobID, "failed", nil, nil, 0, "processing timeout after 5 seconds")
		log.Printf("Job %s timed out", job.JobID)

	case <-ctx.Done():
		return
	}
}

func callAIModel(aiModelURL, storagePath string) (*AIResult, error) {
	return mockAIInference(), nil
}

func mockAIInference() *AIResult {
	time.Sleep(2 * time.Second)

	return &AIResult{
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

func updateStatus(ctx context.Context, db *pgxpool.Pool, jobID uuid.UUID, status string, findings *map[string]any, boxes *[]map[string]any, confidence float64, errorMsg string) {
	var findingsJSON, boxesJSON []byte
	if findings != nil {
		findingsJSON, _ = json.Marshal(findings)
	}
	if boxes != nil {
		boxesJSON, _ = json.Marshal(boxes)
	}

	errMsg := &errorMsg
	if errorMsg == "" {
		errMsg = nil
	}

	var completedAt any
	if status == "done" || status == "failed" {
		completedAt = time.Now()
	}

	_, err := db.Exec(ctx,
		`UPDATE xray_jobs SET status = $1, findings = $2, bounding_boxes = $3, confidence = $4, error_msg = $5, completed_at = $6 WHERE id = $7`,
		status, string(findingsJSON), string(boxesJSON), confidence, errMsg, completedAt, jobID,
	)

	if err != nil {
		log.Printf("Failed to update job %s: %v", jobID, err)
	}
}
