package model

import "time"

const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusDone       = "done"
	StatusFailed     = "failed"
)

const (
	BatchPending       = "pending"
	BatchProcessing    = "processing"
	BatchDone          = "done"
	BatchPartialFailed = "partial_failed"
	BatchFailed        = "failed"
)

type Batch struct {
	ID          string    `json:"id"`
	JobIDs      []string  `json:"job_ids"`
	SubBatchIDs []string  `json:"sub_batch_ids,omitempty"`
	Total       int       `json:"total"`
	Processed   int       `json:"processed"`
	Failed      int       `json:"failed"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Job struct {
	ID          string    `json:"id"`
	BatchID     string    `json:"batch_id"`
	URL         string    `json:"url"`
	Title       string    `json:"title,omitempty"`
	Status      string    `json:"status"`
	OutputFile  string    `json:"output_file,omitempty"`
	DownloadURL string    `json:"download_url,omitempty"`
	MimeType    string    `json:"mime_type,omitempty"`
	SizeBytes   int64     `json:"size_bytes,omitempty"`
	Error       string    `json:"error,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func BatchStatusFromCounts(total, processed, failed int) string {
	finished := processed + failed
	if finished == 0 {
		return BatchPending
	}
	if finished < total {
		return BatchProcessing
	}
	if failed == 0 {
		return BatchDone
	}
	if processed == 0 {
		return BatchFailed
	}
	return BatchPartialFailed
}
