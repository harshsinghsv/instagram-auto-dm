package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"

	"instagram-autodm/internal/crypto"
	"instagram-autodm/internal/rules"
	"instagram-autodm/internal/store"
)

type metaWebhookPayload struct {
	Object string `json:"object"`
	Entry  []struct {
		ID      string `json:"id"`
		Changes []struct {
			Field string `json:"field"`
			Value struct {
				ID      string `json:"id"`
				MediaID string `json:"media_id"`
				Media   *struct {
					ID string `json:"id"`
				} `json:"media"`
				Text string `json:"text"`
				From struct {
					ID       string `json:"id"`
					Username string `json:"username"`
				} `json:"from"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

func (s *Server) handleWebhookVerify(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	mode := r.URL.Query().Get("hub.mode")
	challenge := r.URL.Query().Get("hub.challenge")
	token := r.URL.Query().Get("hub.verify_token")

	if mode == "subscribe" && token != "" && s.cfg.VerifyToken != "" && token == s.cfg.VerifyToken {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(challenge))
		return
	}
	w.WriteHeader(http.StatusForbidden)
}

func (s *Server) handleWebhookEvent(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	_ = r.Body.Close()

	if s.cfg.MetaAppSecret != "" {
		sig := r.Header.Get("X-Hub-Signature-256")
		if !crypto.VerifyMetaSignature(s.cfg.MetaAppSecret, rawBody, sig) {
			s.log.Warn("webhook rejected: invalid HMAC signature")
			writeError(w, http.StatusUnauthorized, "invalid webhook signature")
			return
		}
	} else if !s.cfg.AllowUnsignedDev {
		s.log.Warn("webhook rejected: META_APP_SECRET not configured")
		writeError(w, http.StatusForbidden, "webhook signature verification not configured")
		return
	}

	var payload metaWebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		s.log.Warn("webhook payload decode failed", "err", err)
		w.WriteHeader(http.StatusOK)
		return
	}

	routeAccountParam := p.ByName("account_id")
	ctx := r.Context()

	for _, entry := range payload.Entry {
		for _, ch := range entry.Changes {
			if ch.Field != "comments" {
				continue
			}

			val := ch.Value
			mediaID := val.MediaID
			if mediaID == "" && val.Media != nil {
				mediaID = val.Media.ID
			}
			if val.ID == "" || val.From.ID == "" || mediaID == "" {
				continue
			}

			// Ignore self-comments to prevent reply loops.
			if val.From.ID == entry.ID {
				continue
			}

			if err := s.enqueueComment(ctx, entry.ID, routeAccountParam, val.ID, mediaID, val.From.ID, val.From.Username, val.Text); err != nil {
				s.log.Error("webhook enqueue failed", "comment_id", val.ID, "err", err)
			}
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (s *Server) enqueueComment(
	ctx context.Context,
	platformIGID, routeAccountParam, commentID, postID, userID, username, commentText string,
) error {
	var acctID *int64
	resolvedIGID := platformIGID

	if id, err := s.store.FindAccountID(ctx, platformIGID, routeAccountParam); err == nil && id > 0 {
		acctID = &id
	}

	if acctID != nil {
		candidates, err := s.store.ListRules(ctx, *acctID)
		if err != nil {
			return err
		}
		matched, ok := rules.FindBestMatch(candidates, postID, commentText)
		if !ok {
			return nil
		}

		// Enforce per-rule cooldown window against previously sent DMs.
		if inCooldown, err := s.store.IsInCooldown(ctx, userID, postID, matched.CooldownHours); err != nil {
			return err
		} else if inCooldown {
			s.log.Info("comment skipped due to rule cooldown", "rule_id", matched.ID, "user", username, "post_id", postID)
			return nil
		}

		link := matched.LinkURL
		if matched.TrackedSlug != "" {
			link = s.cfg.BaseURL + "/r/" + matched.TrackedSlug
		}
		dmText := rules.RenderTemplate(matched.DMMessage, username, commentText, link)
		pubText := rules.RenderTemplate(matched.PublicReplyText, username, commentText, link)
		ruleID := matched.ID
		runAfter := time.Now().UTC().Add(time.Duration(matched.DelaySeconds) * time.Second)

		inserted, err := s.store.EnqueueJob(ctx, store.EnqueueParams{
			IGAccountID:     acctID,
			RuleID:          &ruleID,
			PlatformIGID:    resolvedIGID,
			UserID:          userID,
			Username:        username,
			PostID:          postID,
			CommentID:       commentID,
			CommentText:     commentText,
			DMMessage:       dmText,
			PublicReplyText: pubText,
			RunAfter:        runAfter,
			MaxAttempts:     s.cfg.MaxRetries,
		})
		if err == nil && inserted {
			s.log.Info("enqueued automation job", "rule_id", matched.ID, "comment_id", commentID, "user", username)
		}
		return err
	}

	if len(s.cfg.DefaultKeywords) == 0 {
		return nil
	}
	fallbackRule := rules.Rule{
		MatchMode: rules.MatchContains,
		Keywords:  s.cfg.DefaultKeywords,
		DMMessage: s.cfg.DefaultDMMessage,
		Enabled:   true,
	}
	if !rules.Match(fallbackRule, postID, commentText) {
		return nil
	}
	if resolvedIGID == "" {
		resolvedIGID = s.cfg.DefaultIGBusinessID
	}

	dmText := rules.RenderTemplate(s.cfg.DefaultDMMessage, username, commentText, "")
	inserted, err := s.store.EnqueueJob(ctx, store.EnqueueParams{
		PlatformIGID: resolvedIGID,
		UserID:       userID,
		Username:     username,
		PostID:       postID,
		CommentID:    commentID,
		CommentText:  commentText,
		DMMessage:    dmText,
		RunAfter:     time.Now().UTC().Add(s.cfg.DMDelay),
		MaxAttempts:  s.cfg.MaxRetries,
	})
	if err == nil && inserted {
		s.log.Info("enqueued fallback job", "comment_id", commentID, "user", username)
	}
	return err
}
