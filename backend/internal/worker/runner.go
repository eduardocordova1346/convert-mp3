package worker

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/eduardo/convert-mp3/backend/internal/config"
	"github.com/eduardo/convert-mp3/backend/internal/queue"
	"github.com/eduardo/convert-mp3/backend/internal/storage"
)

func Run(ctx context.Context, cfg *config.Config, store *storage.Storage, q *queue.Queue) {
	workdir := cfg.Worker.Workdir
	if err := os.MkdirAll(workdir, 0755); err != nil {
		log.Fatal("workdir:", err)
	}

	concurrency := cfg.Worker.Concurrency
	if concurrency < 1 {
		concurrency = 1
	}

	go runCleanup(ctx, workdir, cfg.Worker.CleanupAge)

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				default:
					jobID, err := q.Dequeue(ctx)
					if err != nil {
						if ctx.Err() != nil {
							return
						}
						time.Sleep(cfg.Worker.PollInterval)
						continue
					}
					func() {
						defer func() {
							if r := recover(); r != nil {
								log.Printf("[worker-%d] panic em job %s: %v", workerID, jobID, r)
							}
						}()
						log.Printf("[worker-%d] iniciando job %s", workerID, jobID)
						ProcessJob(ctx, workerID, jobID, store, workdir)
						log.Printf("[worker-%d] job %s concluído", workerID, jobID)
					}()
				}
			}
		}(i)
	}

	log.Printf("worker started concurrency=%d workdir=%s cleanup_age=%s", concurrency, workdir, cfg.Worker.CleanupAge)
	wg.Wait()
}

func runCleanup(ctx context.Context, workdir string, maxAge time.Duration) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	doCleanup := func() {
		entries, err := os.ReadDir(workdir)
		if err != nil {
			return
		}
		cutoff := time.Now().Add(-maxAge)
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			if info.ModTime().Before(cutoff) {
				p := filepath.Join(workdir, e.Name())
				_ = os.Remove(p)
			}
		}
	}
	doCleanup()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			doCleanup()
		}
	}
}
