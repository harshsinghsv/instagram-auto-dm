package api

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if err := s.store.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unhealthy"})
		return
	}

	qs, _ := s.store.GetQueueStats(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"status":           "healthy",
		"graph_version":    s.cfg.GraphAPIVersion,
		"token_cipher":     s.cipher.Enabled(),
		"hmac_enforced":    s.cfg.MetaAppSecret != "",
		"oauth_configured": s.oauth != nil && s.oauth.Enabled(),
		"queue_pending":    qs.Pending,
		"queue_active":     qs.Processing,
		"queue_failed":     qs.Failed,
	})
}
