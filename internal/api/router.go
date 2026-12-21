package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"

	"instagram-autodm/internal/auth"
	"instagram-autodm/internal/config"
	"instagram-autodm/internal/crypto"
	"instagram-autodm/internal/meta"
	"instagram-autodm/internal/store"
)

type Server struct {
	store  store.Store
	cfg    config.Config
	auth   *auth.Manager
	cipher *crypto.TokenCipher
	oauth  *meta.OAuthClient
	log    *slog.Logger
}

func NewServer(
	st store.Store,
	cfg config.Config,
	authMgr *auth.Manager,
	cipher *crypto.TokenCipher,
	logger *slog.Logger,
) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	oauthClient := meta.NewOAuthClient(meta.OAuthConfig{
		AppID:        cfg.MetaAppID,
		AppSecret:    cfg.MetaAppSecret,
		RedirectURI:  cfg.MetaRedirectURI,
		GraphVersion: cfg.GraphAPIVersion,
	})
	return &Server{
		store:  st,
		cfg:    cfg,
		auth:   authMgr,
		cipher: cipher,
		oauth:  oauthClient,
		log:    logger,
	}
}

// SetOAuthClient overrides the Meta OAuth client (used by tests with fake Meta servers).
func (s *Server) SetOAuthClient(client *meta.OAuthClient) {
	s.oauth = client
}

func (s *Server) Router() http.Handler {
	r := httprouter.New()

	// Health & public tracked redirect
	r.GET("/health", s.handleHealth)
	r.GET("/r/:slug", s.handleTrackedRedirect)

	// Webhooks (Meta verification + HMAC-signed delivery)
	r.GET("/webhook", s.handleWebhookVerify)
	r.POST("/webhook", s.handleWebhookEvent)
	r.GET("/api/accounts/:account_id/webhook/comments", s.handleWebhookVerify)
	r.POST("/api/accounts/:account_id/webhook/comments", s.handleWebhookEvent)

	// Auth
	r.POST("/api/auth/signup", s.handleSignup)
	r.POST("/api/auth/login", s.handleLogin)
	r.GET("/api/auth/me", s.requireAuth(s.handleMe))

	// Accounts & Meta OAuth
	r.GET("/api/accounts", s.requireAuth(s.handleListAccounts))
	r.POST("/api/accounts", s.requireAuth(s.handleConnectAccount))
	r.DELETE("/api/accounts/:account_id", s.requireAuth(s.handleDeleteAccount))
	r.GET("/api/oauth/meta/start", s.requireAuth(s.handleMetaOAuthStart))
	r.GET("/api/oauth/meta/callback", s.handleMetaOAuthCallback)

	// Automation rules & dry-run simulator
	r.GET("/api/accounts/:account_id/rules", s.requireAuth(s.handleListRules))
	r.POST("/api/accounts/:account_id/rules", s.requireAuth(s.handleCreateRule))
	r.PATCH("/api/accounts/:account_id/rules/:rule_id", s.requireAuth(s.handleUpdateRule))
	r.DELETE("/api/accounts/:account_id/rules/:rule_id", s.requireAuth(s.handleDeleteRule))
	r.POST("/api/accounts/:account_id/rules/simulate", s.requireAuth(s.handleSimulateRule))

	// Products & templates
	r.GET("/api/accounts/:account_id/products", s.requireAuth(s.handleListProducts))
	r.POST("/api/accounts/:account_id/products", s.requireAuth(s.handleCreateProduct))
	r.PATCH("/api/accounts/:account_id/products/:product_id", s.requireAuth(s.handleUpdateProduct))
	r.DELETE("/api/accounts/:account_id/products/:product_id", s.requireAuth(s.handleDeleteProduct))

	r.GET("/api/accounts/:account_id/dm-templates", s.requireAuth(s.handleListDMTemplates))
	r.POST("/api/accounts/:account_id/dm-templates", s.requireAuth(s.handleCreateDMTemplate))
	r.PATCH("/api/accounts/:account_id/dm-templates/:template_id", s.requireAuth(s.handleUpdateDMTemplate))
	r.DELETE("/api/accounts/:account_id/dm-templates/:template_id", s.requireAuth(s.handleDeleteDMTemplate))

	// Analytics, delivery logs (with job_id) & retry
	r.GET("/api/analytics", s.requireAuth(s.handleAnalytics))
	r.GET("/api/logs", s.requireAuth(s.handleLogs))
	r.POST("/api/jobs/:job_id/retry", s.requireAuth(s.handleRetryJob))

	return s.recoverMiddleware(s.requestLogMiddleware(s.corsMiddleware(r)))
}

func (s *Server) requireAuth(next httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		claims, err := s.auth.VerifyHeader(r.Header.Get("Authorization"))
		if err != nil {
			writeError(w, http.StatusUnauthorized, err.Error())
			return
		}
		next(w, r.WithContext(auth.WithClaims(r.Context(), claims)), p)
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (s *Server) requestLogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			buf := make([]byte, 8)
			_, _ = rand.Read(buf)
			reqID = hex.EncodeToString(buf)
		}
		w.Header().Set("X-Request-ID", reqID)

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		s.log.Info("http_request",
			"request_id", reqID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func (s *Server) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Error("http panic recovered", "path", r.URL.Path, "panic", rec)
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	allowed := make(map[string]bool, len(s.cfg.CORSOrigins))
	for _, o := range s.cfg.CORSOrigins {
		allowed[o] = true
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (allowed["*"] || allowed[strings.ToLower(origin)]) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func parseIDParam(p httprouter.Params, name string) (int64, error) {
	return strconv.ParseInt(p.ByName(name), 10, 64)
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
