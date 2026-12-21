package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/julienschmidt/httprouter"

	"instagram-autodm/internal/auth"
	"instagram-autodm/internal/crypto"
	"instagram-autodm/internal/rules"
	"instagram-autodm/internal/store"
)

type ruleRequest struct {
	Name            string   `json:"name"`
	PostID          string   `json:"post_id"`
	MatchMode       string   `json:"match_mode"`
	Keywords        []string `json:"keywords"`
	DMMessage       string   `json:"dm_message"`
	PublicReplyText string   `json:"public_reply_text"`
	LinkURL         string   `json:"link_url"`
	DelaySeconds    int      `json:"delay_seconds"`
	CooldownHours   int      `json:"cooldown_hours"`
	Priority        int      `json:"priority"`
	Enabled         *bool    `json:"enabled"`
}

func (s *Server) handleListRules(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	accountID, err := parseIDParam(p, "account_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid account_id")
		return
	}
	owns, err := s.store.UserOwnsAccount(r.Context(), claims.UserID, accountID)
	if err != nil || !owns {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	list, err := s.store.ListRules(r.Context(), accountID)
	if err != nil {
		s.log.Error("list rules failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to load rules")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": list})
}

func (s *Server) handleCreateRule(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	accountID, err := parseIDParam(p, "account_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid account_id")
		return
	}
	owns, err := s.store.UserOwnsAccount(r.Context(), claims.UserID, accountID)
	if err != nil || !owns {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	var req ruleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	rl := rules.Rule{
		IGAccountID:     accountID,
		Name:            strings.TrimSpace(req.Name),
		PostID:          strings.TrimSpace(req.PostID),
		MatchMode:       parseMatchMode(req.MatchMode),
		Keywords:        cleanKeywords(req.Keywords),
		DMMessage:       strings.TrimSpace(req.DMMessage),
		PublicReplyText: strings.TrimSpace(req.PublicReplyText),
		LinkURL:         strings.TrimSpace(req.LinkURL),
		DelaySeconds:    req.DelaySeconds,
		CooldownHours:   req.CooldownHours,
		Priority:        req.Priority,
		Enabled:         enabled,
	}

	// Validate eagerly (including compiling RE2 regex patterns) so bad rules fail fast with 400.
	if err := rules.ValidateRule(rl); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if rl.LinkURL != "" {
		if slug, err := crypto.RandomSlug(5); err == nil {
			if err := s.store.CreateTrackedLink(r.Context(), accountID, slug, rl.LinkURL); err == nil {
				rl.TrackedSlug = slug
			}
		}
	}

	id, err := s.store.CreateRule(r.Context(), rl)
	if err != nil {
		s.log.Error("create rule failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to create rule")
		return
	}

	resp := map[string]any{
		"rule_id":      id,
		"tracked_slug": rl.TrackedSlug,
	}
	if rl.TrackedSlug != "" {
		resp["tracked_url"] = s.cfg.BaseURL + "/r/" + rl.TrackedSlug
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleUpdateRule(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	accountID, err := parseIDParam(p, "account_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid account_id")
		return
	}
	ruleID, err := parseIDParam(p, "rule_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid rule_id")
		return
	}
	owns, err := s.store.UserOwnsAccount(r.Context(), claims.UserID, accountID)
	if err != nil || !owns {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	var req ruleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	rl := rules.Rule{
		ID:              ruleID,
		IGAccountID:     accountID,
		Name:            strings.TrimSpace(req.Name),
		PostID:          strings.TrimSpace(req.PostID),
		MatchMode:       parseMatchMode(req.MatchMode),
		Keywords:        cleanKeywords(req.Keywords),
		DMMessage:       strings.TrimSpace(req.DMMessage),
		PublicReplyText: strings.TrimSpace(req.PublicReplyText),
		LinkURL:         strings.TrimSpace(req.LinkURL),
		DelaySeconds:    req.DelaySeconds,
		CooldownHours:   req.CooldownHours,
		Priority:        req.Priority,
		Enabled:         enabled,
	}

	if err := rules.ValidateRule(rl); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = s.store.UpdateRule(r.Context(), rl)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "rule not found")
		return
	}
	if err != nil {
		s.log.Error("update rule failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to update rule")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"updated": true})
}

func (s *Server) handleDeleteRule(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	accountID, err := parseIDParam(p, "account_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid account_id")
		return
	}
	ruleID, err := parseIDParam(p, "rule_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid rule_id")
		return
	}
	owns, err := s.store.UserOwnsAccount(r.Context(), claims.UserID, accountID)
	if err != nil || !owns {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	err = s.store.DeleteRule(r.Context(), accountID, ruleID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "rule not found")
		return
	}
	if err != nil {
		s.log.Error("delete rule failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to delete rule")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

// handleSimulateRule dry-runs a mock comment against the account's live rules without calling Meta.
func (s *Server) handleSimulateRule(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	accountID, err := parseIDParam(p, "account_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid account_id")
		return
	}
	owns, err := s.store.UserOwnsAccount(r.Context(), claims.UserID, accountID)
	if err != nil || !owns {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	var req struct {
		PostID      string `json:"post_id"`
		Username    string `json:"username"`
		CommentText string `json:"comment_text"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	candidates, err := s.store.ListRules(r.Context(), accountID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load rules")
		return
	}

	matched, ok := rules.FindBestMatch(candidates, strings.TrimSpace(req.PostID), req.CommentText)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"matched": false})
		return
	}

	link := matched.LinkURL
	if matched.TrackedSlug != "" {
		link = s.cfg.BaseURL + "/r/" + matched.TrackedSlug
	}
	renderedDM := rules.RenderTemplate(matched.DMMessage, req.Username, req.CommentText, link)
	renderedPublic := rules.RenderTemplate(matched.PublicReplyText, req.Username, req.CommentText, link)

	writeJSON(w, http.StatusOK, map[string]any{
		"matched":               true,
		"rule":                  matched,
		"rendered_dm":           renderedDM,
		"rendered_public_reply": renderedPublic,
		"resolved_link":         link,
	})
}

func parseMatchMode(raw string) rules.MatchMode {
	mode := strings.ToLower(strings.TrimSpace(raw))
	if mode == "" {
		return rules.MatchContains
	}
	return rules.MatchMode(mode)
}

func cleanKeywords(input []string) []string {
	out := make([]string, 0, len(input))
	for _, kw := range input {
		if trimmed := strings.TrimSpace(kw); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
