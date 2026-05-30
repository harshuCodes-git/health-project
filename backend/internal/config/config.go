package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL        string
	RedisURL           string
	JWTPrivateKey      string
	JWTPublicKey       string
	SpoonacularAPIKey  string
	AIModelURL         string
	FrontendURL        string
	StoragePath        string
	Port               string
	RateLimitPerMinute int
}

func Load() *Config {
	godotenv.Load()
	godotenv.Load("../.env")

	rateLimit := 20
	if rl := os.Getenv("RATE_LIMIT_PER_MINUTE"); rl != "" {
		if v, err := strconv.Atoi(rl); err == nil {
			rateLimit = v
		}
	}

	storagePath := os.Getenv("STORAGE_PATH")
	if storagePath == "" {
		storagePath = "./uploads"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &Config{
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		RedisURL:           os.Getenv("REDIS_URL"),
		JWTPrivateKey:      os.Getenv("JWT_PRIVATE_KEY"),
		JWTPublicKey:       os.Getenv("JWT_PUBLIC_KEY"),
		SpoonacularAPIKey:  os.Getenv("SPOONACULAR_API_KEY"),
		AIModelURL:         os.Getenv("AI_MODEL_URL"),
		FrontendURL:        os.Getenv("FRONTEND_URL"),
		StoragePath:        storagePath,
		Port:               port,
		RateLimitPerMinute: rateLimit,
	}
}
