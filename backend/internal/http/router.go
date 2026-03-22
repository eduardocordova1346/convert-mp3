package http

import (
	"net/http"

	"github.com/eduardo/convert-mp3/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

func NewRouter(batchSvc *service.BatchService, workdir string) http.Handler {
	r := chi.NewRouter()
	r.Use(middlewareCORS)
	batch := NewBatchHandler(batchSvc, workdir)
	r.Route("/batches", func(r chi.Router) {
		r.Post("/", batch.CreateBatch)
		r.Get("/{id}/jobs", batch.GetBatchJobs)
		r.Get("/{id}/zip", batch.GetBatchZip)
		r.Get("/{id}", batch.GetBatch)
	})
	r.Route("/jobs", func(r chi.Router) {
		r.Get("/{id}/download", batch.GetJobDownload)
	})
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"service":"convert-mp3-api","docs":"POST /batches, GET /batches/:id, GET /batches/:id/jobs, GET /jobs/:id/download, GET /health"}`))
	})
	return r
}

func middlewareCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
