package api

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"

	"instagram-autodm/internal/auth"
	"instagram-autodm/internal/store"
)

type oauthStatePayload struct {
	UserID int64  `json:"uid"`
	Nonce  string `json:"n"`
	Exp    int64  `json:"exp"`
}

func (s *Server) signOAuthState(userID int64) (string, error) {
	nonceBuf := make([]byte, 12)
	if _, err := rand.Read(nonceBuf); err != nil {
		return "", err
	}
	raw, err := json.Marshal(oauthStatePayload{
		UserID: userID,
		Nonce:  hex.EncodeToString(nonceBuf),
		Exp:    time.Now().UTC().Add(10 * time.Minute).Unix(),
	})
	if err != nil {
		return "", err
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(raw)
	sig := s.oauthHMAC(payloadB64)
	return payloadB64 + "." + sig, nil
}

func (s *Server) verifyOAuthState(state string) (int64, error) {
	parts := strings.Split(state, ".")
	if len(parts) != 2 {
		return 0, errors.New("malformed state")
	}
	expected := s.oauthHMAC(parts[0])
	if !hmac.Equal([]byte(parts[1]), []byte(expected)) {
		return 0, errors.New("invalid state signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return 0, errors.New("invalid state encoding")
	}
	var p oauthStatePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return 0, errors.New("invalid state payload")
	}
	if p.UserID <= 0 || time.Now().UTC().Unix() > p.Exp {
		return 0, errors.New("expired state")
	}
	return p.UserID, nil
}

func (s *Server) oauthHMAC(payload string) string {
	mac := hmac.New(sha256.New, s.cfg.JWTSecret)
	mac.Write([]byte("meta-oauth:" + payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Server) handleMetaOAuthStart(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if s.oauth == nil || !s.oauth.Enabled() {
		writeError(w, http.StatusNotImplemented, "Meta OAuth is not configured (set META_APP_ID, META_APP_SECRET, META_REDIRECT_URI)")
		return
	}
	claims, _ := auth.ClaimsFromContext(r.Context())
	state, err := s.signOAuthState(claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create oauth state")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"auth_url": s.oauth.BuildAuthURL(state),
	})
}

func (s *Server) handleMetaOAuthCallback(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if s.oauth == nil || !s.oauth.Enabled() {
		s.redirectOAuth(w, r, "error", "oauth_not_configured")
		return
	}
	if errParam := r.URL.Query().Get("error"); errParam != "" {
		s.redirectOAuth(w, r, "error", errParam)
		return
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	if code == "" || state == "" {
		s.redirectOAuth(w, r, "error", "missing_code_or_state")
		return
	}

	userID, err := s.verifyOAuthState(state)
	if err != nil {
		s.log.Warn("oauth state rejected", "err", err)
		s.redirectOAuth(w, r, "error", "invalid_state")
		return
	}

	ctx := r.Context()
	shortToken, err := s.oauth.ExchangeCode(ctx, code)
	if err != nil {
		s.log.Error("oauth code exchange failed", "err", err)
		s.redirectOAuth(w, r, "error", "token_exchange_failed")
		return
	}
	longToken, expiresAt, err := s.oauth.ExchangeLongLived(ctx, shortToken)
	if err != nil {
		s.log.Warn("oauth long-lived exchange failed; using short token", "err", err)
		longToken = shortToken
	}

	profile, err := s.oauth.FetchIGBusinessProfile(ctx, longToken)
	if err != nil {
		s.log.Error("oauth profile fetch failed", "err", err)
		s.redirectOAuth(w, r, "error", "no_ig_business_account")
		return
	}

	encToken, err := s.cipher.Encrypt(longToken)
	if err != nil {
		s.redirectOAuth(w, r, "error", "token_encryption_failed")
		return
	}

	if _, err := s.store.UpsertAccount(ctx, userID, profile.ID, profile.Username, profile.Name, encToken, expiresAt); err != nil {
		if errors.Is(err, store.ErrConflict) {
			s.redirectOAuth(w, r, "error", "account_already_linked")
			return
		}
		s.log.Error("oauth account save failed", "err", err)
		s.redirectOAuth(w, r, "error", "save_failed")
		return
	}

	s.redirectOAuth(w, r, "success", profile.Username)
}

func (s *Server) redirectOAuth(w http.ResponseWriter, r *http.Request, status, value string) {
	base := s.cfg.FrontendURL
	if base == "" {
		base = s.cfg.BaseURL
	}
	q := url.Values{}
	q.Set("oauth", status)
	if status == "success" {
		q.Set("account", value)
	} else {
		q.Set("reason", value)
	}
	http.Redirect(w, r, base+"/?"+q.Encode(), http.StatusFound)
}
