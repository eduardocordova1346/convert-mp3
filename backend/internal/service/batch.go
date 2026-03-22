package service

import (
	"context"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/eduardo/convert-mp3/backend/internal/model"
	"github.com/eduardo/convert-mp3/backend/internal/queue"
	"github.com/eduardo/convert-mp3/backend/internal/storage"
	"github.com/google/uuid"
)

const (
	maxPlaylistItems = 1000
	chunkSize        = 200
)

type BatchService struct {
	storage *storage.Storage
	queue   *queue.Queue
}

func NewBatchService(storage *storage.Storage, queue *queue.Queue) *BatchService {
	return &BatchService{
		storage: storage,
		queue:   queue,
	}
}

func (s *BatchService) CreateBatch(ctx context.Context, rawURLs []string) (*model.Batch, error) {
	expanded := expandAllURLs(ctx, rawURLs)
	urls := normalizeAndValidateURLs(expanded)
	if len(urls) == 0 {
		return nil, ErrNoValidURLs
	}

	if len(urls) <= chunkSize {
		return s.createSingleBatch(ctx, urls)
	}

	chunks := chunkStrings(urls, chunkSize)
	subBatchIDs := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		sub, err := s.createSingleBatch(ctx, chunk)
		if err != nil {
			return nil, err
		}
		subBatchIDs = append(subBatchIDs, sub.ID)
	}

	now := time.Now()
	master := &model.Batch{
		ID:          uuid.NewString(),
		SubBatchIDs: subBatchIDs,
		Total:       len(urls),
		Processed:   0,
		Failed:      0,
		Status:      model.BatchPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.storage.SaveBatch(ctx, master); err != nil {
		return nil, err
	}
	return master, nil
}

func (s *BatchService) createSingleBatch(ctx context.Context, urls []string) (*model.Batch, error) {
	now := time.Now()
	batchID := uuid.NewString()
	jobIDs := make([]string, 0, len(urls))

	for _, u := range urls {
		jobID := uuid.NewString()
		claimed, err := s.storage.TryClaimURL(ctx, u, jobID)
		if err != nil || !claimed {
			continue
		}
		job := &model.Job{
			ID:        jobID,
			BatchID:   batchID,
			URL:       u,
			Status:    model.StatusPending,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := s.storage.SaveJob(ctx, job); err != nil {
			return nil, err
		}
		if err := s.queue.Enqueue(ctx, jobID); err != nil {
			return nil, err
		}
		jobIDs = append(jobIDs, jobID)
	}

	batch := &model.Batch{
		ID:        batchID,
		JobIDs:    jobIDs,
		Total:     len(jobIDs),
		Status:    model.BatchPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.storage.SaveBatch(ctx, batch); err != nil {
		return nil, err
	}
	return batch, nil
}

func (s *BatchService) GetBatch(ctx context.Context, id string) (*model.Batch, error) {
	b, err := s.storage.GetBatch(ctx, id)
	if err != nil || b == nil {
		return b, err
	}
	if len(b.SubBatchIDs) == 0 {
		return b, nil
	}
	var processed, failed int
	for _, subID := range b.SubBatchIDs {
		sub, err := s.storage.GetBatch(ctx, subID)
		if err != nil || sub == nil {
			continue
		}
		processed += sub.Processed
		failed += sub.Failed
	}
	b.Processed = processed
	b.Failed = failed
	b.Status = model.BatchStatusFromCounts(b.Total, processed, failed)
	return b, nil
}

func (s *BatchService) ListBatchJobs(ctx context.Context, batchID string) ([]*model.Job, error) {
	b, err := s.storage.GetBatch(ctx, batchID)
	if err != nil || b == nil {
		return nil, nil
	}
	if len(b.SubBatchIDs) == 0 {
		return s.storage.ListJobsByBatchID(ctx, batchID)
	}
	var all []*model.Job
	for _, subID := range b.SubBatchIDs {
		jobs, err := s.storage.ListJobsByBatchID(ctx, subID)
		if err != nil {
			continue
		}
		all = append(all, jobs...)
	}
	return all, nil
}

func (s *BatchService) GetJob(ctx context.Context, jobID string) (*model.Job, error) {
	return s.storage.GetJob(ctx, jobID)
}

func chunkStrings(s []string, size int) [][]string {
	var chunks [][]string
	for len(s) > 0 {
		if len(s) < size {
			size = len(s)
		}
		chunks = append(chunks, s[:size])
		s = s[size:]
	}
	return chunks
}

func expandAllURLs(ctx context.Context, rawURLs []string) []string {
	var out []string
	for _, raw := range rawURLs {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
			raw = "https://" + raw
		}
		if isPlaylistURL(raw) {
			if videos, err := expandPlaylist(ctx, raw); err == nil && len(videos) > 0 {
				out = append(out, videos...)
				continue
			}
		}
		out = append(out, raw)
	}
	return out
}

func isPlaylistURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if !strings.Contains(host, "youtube.com") {
		return false
	}
	return u.Query().Get("list") != ""
}

func expandPlaylist(ctx context.Context, playlistURL string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	args := []string{
		"--flat-playlist",
		"--print",
		"%(url)s",
		"--no-warnings",
		"--playlist-end",
		"1000",
	}
	args = append(args,
		playlistURL,
	)

	cmd := exec.CommandContext(ctx, "yt-dlp", args...)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var urls []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && line != "NA" {
			urls = append(urls, line)
			if len(urls) >= maxPlaylistItems {
				break
			}
		}
	}
	return urls, nil
}

func normalizeAndValidateURLs(raw []string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, s := range raw {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
			s = "https://" + s
		}
		u, err := url.Parse(s)
		if err != nil {
			continue
		}
		if u.Host == "" {
			continue
		}
		norm := u.String()
		if seen[norm] {
			continue
		}
		seen[norm] = true
		out = append(out, norm)
	}
	return out
}
