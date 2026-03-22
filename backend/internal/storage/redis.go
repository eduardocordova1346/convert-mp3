package storage

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/eduardo/convert-mp3/backend/internal/model"
	"github.com/redis/go-redis/v9"
)

const (
	batchKeyPrefix   = "batch:"
	jobKeyPrefix     = "job:"
	urlLockKeyPrefix = "urllock:"
)

type Storage struct {
	client    *redis.Client
	batchTTL  time.Duration
	jobTTL    time.Duration
}

func New(client *redis.Client, batchTTL, jobTTL time.Duration) *Storage {
	if batchTTL <= 0 {
		batchTTL = 48 * time.Hour
	}
	if jobTTL <= 0 {
		jobTTL = 48 * time.Hour
	}
	return &Storage{client: client, batchTTL: batchTTL, jobTTL: jobTTL}
}

func batchKey(id string) string { return batchKeyPrefix + id }
func jobKey(id string) string   { return jobKeyPrefix + id }
func urlLockKey(u string) string {
	h := sha256.Sum256([]byte(u))
	return fmt.Sprintf("%s%x", urlLockKeyPrefix, h)
}

func (s *Storage) TryClaimURL(ctx context.Context, u, jobID string) (bool, error) {
	ok, err := s.client.SetNX(ctx, urlLockKey(u), jobID, s.jobTTL).Result()
	return ok, err
}

func (s *Storage) ReleaseURL(ctx context.Context, u string) {
	_ = s.client.Del(ctx, urlLockKey(u)).Err()
}

func (s *Storage) SaveBatch(ctx context.Context, b *model.Batch) error {
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, batchKey(b.ID), data, s.batchTTL).Err()
}

func (s *Storage) GetBatch(ctx context.Context, id string) (*model.Batch, error) {
	data, err := s.client.Get(ctx, batchKey(id)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	var b model.Batch
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (s *Storage) UpdateBatchProgress(ctx context.Context, batchID string, processed, failed int, status string) error {
	b, err := s.GetBatch(ctx, batchID)
	if err != nil || b == nil {
		return fmt.Errorf("batch not found: %s", batchID)
	}
	b.Processed = processed
	b.Failed = failed
	b.Status = status
	b.UpdatedAt = time.Now()
	return s.SaveBatch(ctx, b)
}

func (s *Storage) SaveJob(ctx context.Context, j *model.Job) error {
	data, err := json.Marshal(j)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, jobKey(j.ID), data, s.jobTTL).Err()
}

func (s *Storage) GetJob(ctx context.Context, id string) (*model.Job, error) {
	data, err := s.client.Get(ctx, jobKey(id)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	var j model.Job
	if err := json.Unmarshal(data, &j); err != nil {
		return nil, err
	}
	return &j, nil
}

func (s *Storage) UpdateJobResult(ctx context.Context, jobID, status, outputFile, downloadURL, mimeType, title string, sizeBytes int64, errMsg string) error {
	j, err := s.GetJob(ctx, jobID)
	if err != nil || j == nil {
		return fmt.Errorf("job not found: %s", jobID)
	}
	j.Status = status
	j.OutputFile = outputFile
	j.DownloadURL = downloadURL
	j.MimeType = mimeType
	j.Title = title
	j.SizeBytes = sizeBytes
	j.Error = errMsg
	j.UpdatedAt = time.Now()
	return s.SaveJob(ctx, j)
}

func (s *Storage) ListJobsByBatchID(ctx context.Context, batchID string) ([]*model.Job, error) {
	b, err := s.GetBatch(ctx, batchID)
	if err != nil || b == nil {
		return nil, nil
	}
	out := make([]*model.Job, 0, len(b.JobIDs))
	for _, id := range b.JobIDs {
		j, _ := s.GetJob(ctx, id)
		if j != nil {
			out = append(out, j)
		}
	}
	return out, nil
}
