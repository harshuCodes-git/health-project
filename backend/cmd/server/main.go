package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joyita/backend/internal/auth"
	"github.com/joyita/backend/internal/config"
	"github.com/joyita/backend/internal/database"
	"github.com/joyita/backend/internal/handlers"
	"github.com/joyita/backend/internal/middleware"
	"github.com/joyita/backend/internal/storage"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisURL,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer rdb.Close()

	jwtManager, err := auth.NewJWTManager(cfg.JWTPrivateKey, cfg.JWTPublicKey)
	if err != nil {
		log.Fatalf("Failed to initialize JWT manager: %v", err)
	}

	store, err := storage.NewLocalStorage(cfg.StoragePath)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	app := fiber.New(fiber.Config{
		BodyLimit:      10 * 1024 * 1024,
		ReadBufferSize: 8192,
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.FrontendURL,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	rateLimitMiddleware := middleware.RateLimit(rdb, cfg.RateLimitPerMinute)
	authMiddleware := middleware.AuthRequired(jwtManager)

	authHandler := handlers.NewAuthHandler(db, rdb, jwtManager)
	userHandler := handlers.NewUserHandler(db)
	healthHandler := handlers.NewHealthHandler(db, rdb)
	calculatorHandler := handlers.NewCalculatorHandler(db)
	xrayHandler := handlers.NewXRayHandler(db, rdb, store)
	nutritionHandler := handlers.NewNutritionHandler(db, rdb, cfg.SpoonacularAPIKey)

	api := app.Group("/api")

	auth := api.Group("/auth")
	auth.Post("/register", rateLimitMiddleware, authHandler.Register)
	auth.Post("/login", rateLimitMiddleware, authHandler.Login)
	auth.Post("/refresh", authHandler.Refresh)
	auth.Post("/logout", authHandler.Logout)

	users := api.Group("/users", authMiddleware)
	users.Get("/me", userHandler.GetProfile)
	users.Put("/me", userHandler.UpdateProfile)

	health := api.Group("/health-logs", authMiddleware)
	health.Post("/", healthHandler.CreateLog)
	health.Get("/", healthHandler.GetLogs)
	health.Get("/chart", healthHandler.GetChart)
	health.Put("/:id", healthHandler.UpdateLog)
	health.Delete("/:id", healthHandler.DeleteLog)

	calc := api.Group("/calculators")
	calc.Get("/bmi", calculatorHandler.BMI)
	calc.Get("/bmr", authMiddleware, calculatorHandler.BMR)
	calc.Get("/tdee", authMiddleware, calculatorHandler.TDEE)

	xray := api.Group("/xray", authMiddleware)
	xray.Post("/upload", xrayHandler.Upload)
	xray.Get("/status/:job_id", xrayHandler.GetStatus)

	api.Post("/nutrition/recommend", authMiddleware, nutritionHandler.Recommend)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")
	app.Shutdown()
}
