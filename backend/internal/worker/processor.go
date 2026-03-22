package worker

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/eduardo/convert-mp3/backend/internal/model"
	"github.com/eduardo/convert-mp3/backend/internal/storage"
)

const (
	mimeMP3         = "audio/mpeg"
	downloadTimeout = 10 * time.Minute
)

func ProcessJob(
	ctx context.Context,
	workerID int,
	jobID string,
	store *storage.Storage,
	workdir string,
) {
	j, err := store.GetJob(ctx, jobID)
	if err != nil || j == nil {
		return
	}

	_ = store.UpdateJobResult(ctx, jobID, model.StatusProcessing, "", "", "", "", 0, "")

	outputPath := filepath.Join(workdir, jobID+".mp3")
	outputTemplate := filepath.Join(workdir, jobID+".%(ext)s")

	ctxDL, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()

	args := []string{
		"-x",
		"--audio-format",
		"mp3",
		"--audio-quality",
		"0",
		"--concurrent-fragments",
		"4",
		"--no-playlist",
		"--no-warnings",
		"-o",
		outputTemplate,
	}
	args = append(args,
		j.URL,
	)

	cmd := exec.CommandContext(ctxDL, "yt-dlp", args...)
	cmd.Dir = workdir
	out, errRun := cmd.CombinedOutput()

	if errRun != nil {
		errMsg := strings.TrimSpace(string(out))
		if errMsg == "" {
			errMsg = errRun.Error()
		}
		if len(errMsg) > 500 {
			errMsg = errMsg[:500] + "..."
		}
		_ = store.UpdateJobResult(ctx, jobID, model.StatusFailed, "", "", "", "", 0, errMsg)
		store.ReleaseURL(ctx, j.URL)
		updateBatchStatus(ctx, store, j.BatchID)
		return
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		_ = store.UpdateJobResult(ctx, jobID, model.StatusFailed, "", "", "", "", 0, "arquivo gerado não encontrado")
		store.ReleaseURL(ctx, j.URL)
		updateBatchStatus(ctx, store, j.BatchID)
		return
	}

	title := fetchTitle(ctx, j.URL)

	sizeBytes := info.Size()
	downloadPath := "/jobs/" + jobID + "/download"
	if err := store.UpdateJobResult(ctx, jobID, model.StatusDone, outputPath, downloadPath, mimeMP3, title, sizeBytes, ""); err != nil {
		return
	}
	store.ReleaseURL(ctx, j.URL)
	updateBatchStatus(ctx, store, j.BatchID)
}

func fetchTitle(ctx context.Context, videoURL string) string {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	args := []string{
		"--print",
		"%(title)s",
		"--skip-download",
		"--no-warnings",
		"--no-playlist",
	}
	args = append(args,
		videoURL,
	)

	cmd := exec.CommandContext(ctx, "yt-dlp", args...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func updateBatchStatus(ctx context.Context, store *storage.Storage, batchID string) {
	batch, _ := store.GetBatch(ctx, batchID)
	if batch == nil {
		return
	}
	processed, failed := 0, 0
	for _, id := range batch.JobIDs {
		job, _ := store.GetJob(ctx, id)
		if job == nil {
			continue
		}
		switch job.Status {
		case model.StatusDone:
			processed++
		case model.StatusFailed:
			failed++
		}
	}
	status := model.BatchStatusFromCounts(batch.Total, processed, failed)
	_ = store.UpdateBatchProgress(ctx, batchID, processed, failed, status)
}
