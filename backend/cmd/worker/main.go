package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/eduardo/convert-mp3/backend/internal/config"
	"github.com/eduardo/convert-mp3/backend/internal/queue"
	"github.com/eduardo/convert-mp3/backend/internal/storage"
	"github.com/eduardo/convert-mp3/backend/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("config:", err)
	}

	rdb, err := storage.NewClient(context.Background(), storage.RedisOptions{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err != nil {
		log.Fatal("redis:", err)
	}
	defer rdb.Close()

	store := storage.New(rdb, cfg.Storage.BatchTTL, cfg.Storage.JobTTL)
	q := queue.New(rdb)

	runCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go worker.Run(runCtx, cfg, store, q)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancel()
	log.Println("worker stopped")
}
