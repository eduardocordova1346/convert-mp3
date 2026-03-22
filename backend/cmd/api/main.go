package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eduardo/convert-mp3/backend/internal/config"
	backendhttp "github.com/eduardo/convert-mp3/backend/internal/http"
	"github.com/eduardo/convert-mp3/backend/internal/queue"
	"github.com/eduardo/convert-mp3/backend/internal/service"
	"github.com/eduardo/convert-mp3/backend/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("config:", err)
	}

	ctx := context.Background()
	rdb, err := storage.NewClient(ctx, storage.RedisOptions{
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
	batchSvc := service.NewBatchService(store, q)
	router := backendhttp.NewRouter(batchSvc, cfg.API.Workdir)

	addr := cfg.API.Host + ":" + cfg.API.Port
	srv := &http.Server{Addr: addr, Handler: router}

	go func() {
		log.Println("api listening on", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Println("shutdown:", err)
	}
	log.Println("api stopped")
}
