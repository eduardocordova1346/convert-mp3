package http

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/eduardo/convert-mp3/backend/internal/service"
)

type BatchHandler struct {
	svc     *service.BatchService
	workdir string
}

func NewBatchHandler(svc *service.BatchService, workdir string) *BatchHandler {
	return &BatchHandler{svc: svc, workdir: workdir}
}

type CreateBatchRequest struct {
	URLs []string `json:"urls"`
}

func (h *BatchHandler) CreateBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req CreateBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if len(req.URLs) == 0 {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "urls is required and must not be empty"})
		return
	}

	batch, err := h.svc.CreateBatch(r.Context(), req.URLs)
	if err != nil {
		if err == service.ErrNoValidURLs {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "no valid URLs provided"})
			return
		}
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create batch"})
		return
	}
	respondJSON(w, http.StatusCreated, batch)
}

func (h *BatchHandler) GetBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := chi.URLParam(r, "id")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "batch id is required"})
		return
	}

	batch, err := h.svc.GetBatch(r.Context(), id)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get batch"})
		return
	}
	if batch == nil {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "batch not found"})
		return
	}
	respondJSON(w, http.StatusOK, batch)
}

func (h *BatchHandler) GetBatchJobs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	batchID := chi.URLParam(r, "id")
	if batchID == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "batch id is required"})
		return
	}

	jobs, err := h.svc.ListBatchJobs(r.Context(), batchID)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list jobs"})
		return
	}
	if jobs == nil {
		respondJSON(w, http.StatusOK, []interface{}{})
		return
	}
	respondJSON(w, http.StatusOK, jobs)
}

func (h *BatchHandler) GetJobDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	jobID := chi.URLParam(r, "id")
	if jobID == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "job id is required"})
		return
	}

	job, err := h.svc.GetJob(r.Context(), jobID)
	if err != nil || job == nil {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
		return
	}
	if job.OutputFile == "" || job.Status != "done" {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "file not available"})
		return
	}

	absPath, err := filepath.Abs(job.OutputFile)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "invalid path"})
		return
	}
	absWorkdir, err := filepath.Abs(h.workdir)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "invalid workdir"})
		return
	}
	if !strings.HasPrefix(absPath, absWorkdir) {
		respondJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return
	}

	mime := job.MimeType
	if mime == "" {
		mime = "audio/mpeg"
	}
	filename := buildFilename(job.Title)
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
	http.ServeFile(w, r, absPath)
}

func buildFilename(title string) string {
	if title == "" {
		return "audio.mp3"
	}
	replacer := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-", "*", "-",
		"?", "", "\"", "", "<", "", ">", "", "|", "",
	)
	name := strings.TrimSpace(replacer.Replace(title))
	if len(name) > 180 {
		name = name[:180]
	}
	if name == "" {
		return "audio.mp3"
	}
	return name + ".mp3"
}

func (h *BatchHandler) GetBatchZip(w http.ResponseWriter, r *http.Request) {
	batchID := chi.URLParam(r, "id")
	if batchID == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "batch id is required"})
		return
	}

	zipName := strings.TrimSpace(r.URL.Query().Get("name"))
	if zipName == "" {
		zipName = "musicas"
	}
	zipName = sanitizeFilename(zipName)

	jobs, err := h.svc.ListBatchJobs(r.Context(), batchID)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list jobs"})
		return
	}

	absWorkdir, err := filepath.Abs(h.workdir)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "invalid workdir"})
		return
	}

	type entry struct {
		path string
		name string
	}
	var entries []entry
	seen := map[string]int{}
	for _, job := range jobs {
		if job.Status != "done" || job.OutputFile == "" {
			continue
		}
		absPath, err := filepath.Abs(job.OutputFile)
		if err != nil || !strings.HasPrefix(absPath, absWorkdir) {
			continue
		}
		if _, err := os.Stat(absPath); err != nil {
			continue
		}
		fname := buildFilename(job.Title)
		if n := seen[fname]; n > 0 {
			base := strings.TrimSuffix(fname, ".mp3")
			fname = fmt.Sprintf("%s (%d).mp3", base, n+1)
		}
		seen[fname]++
		entries = append(entries, entry{path: absPath, name: fname})
	}

	if len(entries) == 0 {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "no completed files"})
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+zipName+`.zip"`)
	w.Header().Set("Transfer-Encoding", "chunked")

	zw := zip.NewWriter(w)
	defer zw.Close()

	for _, e := range entries {
		fw, err := zw.Create(e.name)
		if err != nil {
			continue
		}
		f, err := os.Open(e.path)
		if err != nil {
			continue
		}
		_, _ = io.Copy(fw, f)
		f.Close()
	}
}

func sanitizeFilename(s string) string {
	replacer := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-", "*", "-",
		"?", "", "\"", "", "<", "", ">", "", "|", "",
	)
	s = strings.TrimSpace(replacer.Replace(s))
	if len(s) > 120 {
		s = s[:120]
	}
	if s == "" {
		return "musicas"
	}
	return s
}

func respondJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
