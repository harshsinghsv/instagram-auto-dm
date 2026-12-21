package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"

	"instagram-autodm/internal/auth"
	"instagram-autodm/internal/store"
)

func (s *Server) handleAnalytics(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	summary, err := s.store.GetAnalytics(r.Context(), claims.UserID)
	if err != nil {
		s.log.Error("analytics query failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to load analytics")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 1 && v <= 200 {
			limit = v
		}
	}

	items, err := s.store.ListLogs(r.Context(), claims.UserID, limit)
	if err != nil {
		s.log.Error("logs query failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to load logs")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"logs": items})
}

func (s *Server) handleRetryJob(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	jobID, err := parseIDParam(p, "job_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid job_id")
		return
	}

	err = s.store.RetryFailedJob(r.Context(), claims.UserID, jobID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "failed job not found")
		return
	}
	if err != nil {
		s.log.Error("retry job failed", "job_id", jobID, "err", err)
		writeError(w, http.StatusInternalServerError, "failed to retry job")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"requeued": true, "job_id": jobID})
}

func (s *Server) handleTrackedRedirect(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	slug := strings.TrimSpace(p.ByName("slug"))
	if slug == "" {
		http.NotFound(w, r)
		return
	}

	targetURL, err := s.store.ClickTrackedLink(r.Context(), slug)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "redirect lookup failed", http.StatusInternalServerError)
		return
	}

	if !strings.HasPrefix(targetURL, "https://") && !strings.HasPrefix(targetURL, "http://") {
		http.Error(w, "invalid redirect target", http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, targetURL, http.StatusFound)
}
