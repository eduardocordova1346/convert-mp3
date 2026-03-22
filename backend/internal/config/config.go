package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	API     API
	Redis   Redis
	Worker  Worker
	Storage Storage
}

type API struct {
	Port    string
	Host    string
	Workdir string
}

type Redis struct {
	Addr     string
	Password string
	DB       int
}

type Worker struct {
	Concurrency  int
	PollInterval time.Duration
	Workdir      string
	CleanupAge   time.Duration
}

type Storage struct {
	BatchTTL time.Duration
	JobTTL   time.Duration
}

func Load() (*Config, error) {
	concurrency := getEnvInt("WORKER_CONCURRENCY", 2)
	if concurrency < 1 {
		concurrency = 1
	}

	pollStr := getEnv("WORKER_POLL_INTERVAL", "1s")
	poll, _ := time.ParseDuration(pollStr)
	if poll <= 0 {
		poll = time.Second
	}

	workdir := getEnv("WORKDIR", "./workdir")

	cleanupStr := getEnv("CLEANUP_AGE", "24h")
	cleanupAge, _ := time.ParseDuration(cleanupStr)
	if cleanupAge <= 0 {
		cleanupAge = 24 * time.Hour
	}

	batchTTLStr := getEnv("BATCH_TTL", "48h")
	batchTTL, _ := time.ParseDuration(batchTTLStr)
	if batchTTL <= 0 {
		batchTTL = 48 * time.Hour
	}

	jobTTLStr := getEnv("JOB_TTL", "48h")
	jobTTL, _ := time.ParseDuration(jobTTLStr)
	if jobTTL <= 0 {
		jobTTL = 48 * time.Hour
	}

	return &Config{
		API: API{
			Port:    getEnv("API_PORT", "8050"),
			Host:    getEnv("API_HOST", "0.0.0.0"),
			Workdir: workdir,
		},
		Redis: Redis{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		Worker: Worker{
			Concurrency:  concurrency,
			PollInterval: poll,
			Workdir:      workdir,
			CleanupAge:   cleanupAge,
		},
		Storage: Storage{
			BatchTTL: batchTTL,
			JobTTL:   jobTTL,
		},
	}, nil
}

func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if value := os.Getenv(key); value != "" {
		number, _ := strconv.Atoi(value)
		return number
	}

	return defaultVal
}
