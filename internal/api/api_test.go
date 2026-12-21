package api

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"instagram-autodm/internal/auth"
	"instagram-autodm/internal/config"
	"instagram-autodm/internal/crypto"
	"instagram-autodm/internal/meta"
	"instagram-autodm/internal/rules"
	"instagram-autodm/internal/store"
)

type fakeStore struct {
	mu        sync.Mutex
	nextID    int64
	users     map[string]store.User
	accounts  map[int64]store.Account
	products  map[int64][]store.Product
	templates map[int64][]store.DMTemplate
	rules     map[int64][]rules.Rule
	links     map[string]string
	enqueued  []store.EnqueueParams
	cooldown  bool
	logs      []store.LogItem
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		nextID:    1,
		users:     make(map[string]store.User),
		accounts:  make(map[int64]store.Account),
		products:  make(map[int64][]store.Product),
		templates: make(map[int64][]store.DMTemplate),
		rules:     make(map[int64][]rules.Rule),
		links:     make(map[string]string),
	}
}

func (f *fakeStore) Ping(context.Context) error { return nil }

func (f *fakeStore) CreateUser(_ context.Context, email, passwordHash, name string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.users[email]; ok {
		return 0, store.ErrConflict
	}
	id := f.nextID
	f.nextID++
	f.users[email] = store.User{ID: id, Email: email, PasswordHash: passwordHash, Name: name}
	return id, nil
}

func (f *fakeStore) GetUserByEmail(_ context.Context, email string) (store.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[email]
	if !ok {
		return store.User{}, store.ErrNotFound
	}
	return u, nil
}

func (f *fakeStore) GetUserByID(_ context.Context, userID int64) (store.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, u := range f.users {
		if u.ID == userID {
			return u, nil
		}
	}
	return store.User{}, store.ErrNotFound
}

func (f *fakeStore) ListAccounts(_ context.Context, userID int64) ([]store.Account, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]store.Account, 0)
	for _, a := range f.accounts {
		if a.AppUserID == userID {
			out = append(out, a)
		}
	}
	return out, nil
}

func (f *fakeStore) UpsertAccount(_ context.Context, userID int64, igID, username, name, token string, expiresAt *time.Time) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, a := range f.accounts {
		if a.IGBusinessID == igID {
			if a.AppUserID != userID {
				return 0, store.ErrConflict
			}
			a.AccessToken = token
			a.Username = username
			a.Name = name
			a.TokenExpiresAt = expiresAt
			f.accounts[id] = a
			return id, nil
		}
	}
	id := f.nextID
	f.nextID++
	f.accounts[id] = store.Account{ID: id, AppUserID: userID, IGBusinessID: igID, Username: username, Name: name, AccessToken: token, Platform: "instagram", TokenExpiresAt: expiresAt}
	return id, nil
}

func (f *fakeStore) DeleteAccount(_ context.Context, userID, accountID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	a, ok := f.accounts[accountID]
	if !ok || a.AppUserID != userID {
		return store.ErrNotFound
	}
	delete(f.accounts, accountID)
	return nil
}

func (f *fakeStore) UserOwnsAccount(_ context.Context, userID, accountID int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	a, ok := f.accounts[accountID]
	return ok && a.AppUserID == userID, nil
}

func (f *fakeStore) FindAccountID(_ context.Context, platformIGID, _ string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, a := range f.accounts {
		if a.IGBusinessID == platformIGID {
			return id, nil
		}
	}
	return 0, store.ErrNotFound
}

func (f *fakeStore) GetAccountToken(_ context.Context, accountID int64) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	a, ok := f.accounts[accountID]
	if !ok {
		return "", store.ErrNotFound
	}
	return a.AccessToken, nil
}

func (f *fakeStore) ListProducts(_ context.Context, accountID int64) ([]store.Product, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]store.Product(nil), f.products[accountID]...), nil
}

func (f *fakeStore) CreateProduct(_ context.Context, p store.Product) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p.ID = f.nextID
	f.nextID++
	f.products[p.IGAccountID] = append(f.products[p.IGAccountID], p)
	return p.ID, nil
}

func (f *fakeStore) UpdateProduct(_ context.Context, p store.Product) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	list := f.products[p.IGAccountID]
	for i := range list {
		if list[i].ID == p.ID {
			list[i] = p
			return nil
		}
	}
	return store.ErrNotFound
}

func (f *fakeStore) DeleteProduct(_ context.Context, accountID, productID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	list := f.products[accountID]
	for i := range list {
		if list[i].ID == productID {
			f.products[accountID] = append(list[:i], list[i+1:]...)
			return nil
		}
	}
	return store.ErrNotFound
}

func (f *fakeStore) ListDMTemplates(_ context.Context, accountID int64) ([]store.DMTemplate, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]store.DMTemplate(nil), f.templates[accountID]...), nil
}

func (f *fakeStore) CreateDMTemplate(_ context.Context, t store.DMTemplate) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t.ID = f.nextID
	f.nextID++
	f.templates[t.IGAccountID] = append(f.templates[t.IGAccountID], t)
	return t.ID, nil
}

func (f *fakeStore) UpdateDMTemplate(_ context.Context, t store.DMTemplate) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	list := f.templates[t.IGAccountID]
	for i := range list {
		if list[i].ID == t.ID {
			list[i] = t
			return nil
		}
	}
	return store.ErrNotFound
}

func (f *fakeStore) DeleteDMTemplate(_ context.Context, accountID, templateID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	list := f.templates[accountID]
	for i := range list {
		if list[i].ID == templateID {
			f.templates[accountID] = append(list[:i], list[i+1:]...)
			return nil
		}
	}
	return store.ErrNotFound
}

func (f *fakeStore) ListRules(_ context.Context, accountID int64) ([]rules.Rule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]rules.Rule(nil), f.rules[accountID]...), nil
}

func (f *fakeStore) CreateRule(_ context.Context, r rules.Rule) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r.ID = f.nextID
	f.nextID++
	f.rules[r.IGAccountID] = append(f.rules[r.IGAccountID], r)
	return r.ID, nil
}

func (f *fakeStore) UpdateRule(context.Context, rules.Rule) error  { return nil }
func (f *fakeStore) DeleteRule(context.Context, int64, int64) error { return nil }

func (f *fakeStore) CreateTrackedLink(_ context.Context, _ int64, slug, targetURL string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.links[slug] = targetURL
	return nil
}

func (f *fakeStore) ClickTrackedLink(_ context.Context, slug string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	target, ok := f.links[slug]
	if !ok {
		return "", store.ErrNotFound
	}
	return target, nil
}

func (f *fakeStore) IsInCooldown(context.Context, string, string, int) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.cooldown, nil
}

func (f *fakeStore) EnqueueJob(_ context.Context, p store.EnqueueParams) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.enqueued = append(f.enqueued, p)
	return true, nil
}

func (f *fakeStore) RecoverStaleJobs(context.Context, time.Duration) (int64, error) { return 0, nil }
func (f *fakeStore) ClaimNextJob(context.Context) (store.Job, bool, error)          { return store.Job{}, false, nil }
func (f *fakeStore) RescheduleJob(context.Context, int64, time.Time, string) error  { return nil }
func (f *fakeStore) CompleteJob(context.Context, store.Job, string, string, string) error {
	return nil
}
func (f *fakeStore) RetryFailedJob(context.Context, int64, int64) error { return nil }
func (f *fakeStore) GetQueueStats(context.Context) (store.QueueStats, error) {
	return store.QueueStats{}, nil
}
func (f *fakeStore) GetAnalytics(context.Context, int64) (store.AnalyticsSummary, error) {
	return store.AnalyticsSummary{TopPosts: []store.PostStat{}}, nil
}
func (f *fakeStore) ListLogs(_ context.Context, _ int64, _ int) ([]store.LogItem, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.logs, nil
}

func newTestServer(t *testing.T) (http.Handler, *fakeStore, string) {
	t.Helper()
	st := newFakeStore()
	secret := []byte("0123456789abcdef0123456789abcdef")
	cipher, err := crypto.NewTokenCipher(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		BaseURL:       "https://autodm.test",
		JWTSecret:     secret,
		MetaAppSecret: "meta-test-secret",
		VerifyToken:   "verify-me",
		MaxRetries:    4,
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := NewServer(st, cfg, auth.NewManager(secret, time.Hour), cipher, logger)
	return srv.Router(), st, cfg.MetaAppSecret
}

func signMeta(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestAuthRulesWebhookAndTrackedLinks(t *testing.T) {
	handler, st, appSecret := newTestServer(t)

	// 1. Signup
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/signup", bytes.NewBufferString(`{"email":"harsh@test.com","password":"password123","name":"Harsh"}`))
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("signup status=%d body=%s", rec.Code, rec.Body.String())
	}
	var signupResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &signupResp)
	authHdr := "Bearer " + signupResp.Token

	// 2. Unauthenticated protected route must be rejected
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/accounts", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	// 3. Connect IG account (token should be stored encrypted)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/accounts", bytes.NewBufferString(`{"ig_business_id":"ig_100","access_token":"raw-secret-token","ig_username":"harsh"}`))
	req.Header.Set("Authorization", authHdr)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("connect status=%d body=%s", rec.Code, rec.Body.String())
	}
	var acctResp struct {
		AccountID int64 `json:"account_id"`
		Encrypted bool  `json:"encrypted"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &acctResp)
	if !acctResp.Encrypted || !strings.HasPrefix(st.accounts[acctResp.AccountID].AccessToken, "enc:v1:") {
		t.Fatalf("expected token to be encrypted at rest")
	}

	// 4. Invalid regex rule must fail fast with 400
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/accounts/2/rules", bytes.NewBufferString(`{"name":"bad","match_mode":"regex","keywords":["[unclosed"],"dm_message":"hi"}`))
	req.Header.Set("Authorization", authHdr)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid regex, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 5. Valid rule creates a tracked link slug
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/accounts/2/rules", bytes.NewBufferString(`{"name":"Guide","match_mode":"contains","keywords":["guide"],"dm_message":"Hey @{{username}} {{link}}","public_reply_text":"Sent!","link_url":"https://swiftdl.harshhh.me","cooldown_hours":24}`))
	req.Header.Set("Authorization", authHdr)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create rule status=%d body=%s", rec.Code, rec.Body.String())
	}
	var ruleResp struct {
		TrackedSlug string `json:"tracked_slug"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &ruleResp)
	if ruleResp.TrackedSlug == "" {
		t.Fatal("expected tracked_slug to be created")
	}

	// 6. Tracked redirect works cleanly & blocks non-http schemes
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/r/"+ruleResp.TrackedSlug, nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://swiftdl.harshhh.me" {
		t.Fatalf("unexpected redirect: %d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	st.links["evil"] = "javascript:alert(1)"
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/r/evil", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for javascript: redirect, got %d", rec.Code)
	}

	// 7. Webhook rejects invalid signature and accepts valid HMAC-SHA256
	payload := []byte(`{"object":"instagram","entry":[{"id":"ig_100","changes":[{"field":"comments","value":{"id":"cmt_1","media_id":"post_1","text":"send guide","from":{"id":"u_9","username":"alex"}}}]}]}`)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(payload))
	req.Header.Set("X-Hub-Signature-256", "sha256=deadbeef")
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on bad HMAC, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(payload))
	req.Header.Set("X-Hub-Signature-256", signMeta(appSecret, payload))
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || len(st.enqueued) != 1 {
		t.Fatalf("expected 200 and 1 enqueued job, got %d len=%d", rec.Code, len(st.enqueued))
	}
	if !strings.Contains(st.enqueued[0].DMMessage, "https://autodm.test/r/"+ruleResp.TrackedSlug) {
		t.Fatalf("expected tracked link rendered into DM, got %q", st.enqueued[0].DMMessage)
	}

	// 8. Cooldown blocks repeat comment cleanly
	st.cooldown = true
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(payload))
	req.Header.Set("X-Hub-Signature-256", signMeta(appSecret, payload))
	handler.ServeHTTP(rec, req)
	if len(st.enqueued) != 1 {
		t.Fatalf("expected cooldown to skip repeat comment, got %d jobs", len(st.enqueued))
	}

	// 9. /api/logs exposes job_id for frontend retry buttons
	jid := int64(77)
	st.logs = []store.LogItem{{ID: 1, JobID: &jid, Status: "failed"}}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/logs", nil)
	req.Header.Set("Authorization", authHdr)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"job_id":77`) {
		t.Fatalf("expected job_id in logs response, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestProductsTemplatesAndOAuthFlow(t *testing.T) {
	st := newFakeStore()
	secret := []byte("0123456789abcdef0123456789abcdef")
	cipher, err := crypto.NewTokenCipher(strings.Repeat("cd", 32))
	if err != nil {
		t.Fatal(err)
	}

	fakeMeta := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/oauth/access_token"):
			if r.URL.Query().Get("grant_type") == "fb_exchange_token" {
				_, _ = w.Write([]byte(`{"access_token":"long-token-xyz","expires_in":5184000}`))
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"short-token-abc"}`))
		case strings.Contains(r.URL.Path, "/me/accounts"):
			_, _ = w.Write([]byte(`{"data":[{"instagram_business_account":{"id":"ig_999","username":"oauthuser","name":"OAuth Creator"}}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer fakeMeta.Close()

	cfg := config.Config{
		BaseURL:         "https://autodm.test",
		FrontendURL:     "https://app.test",
		JWTSecret:       secret,
		MetaAppID:       "app_123",
		MetaAppSecret:   "secret_456",
		MetaRedirectURI: "https://autodm.test/api/oauth/meta/callback",
		GraphAPIVersion: "v22.0",
	}
	srv := NewServer(st, cfg, auth.NewManager(secret, time.Hour), cipher, slog.New(slog.NewTextHandler(io.Discard, nil)))
	srv.SetOAuthClient(meta.NewOAuthClient(meta.OAuthConfig{
		AppID:        cfg.MetaAppID,
		AppSecret:    cfg.MetaAppSecret,
		RedirectURI:  cfg.MetaRedirectURI,
		GraphVersion: cfg.GraphAPIVersion,
		DialogBase:   fakeMeta.URL,
		GraphBase:    fakeMeta.URL,
		HTTPClient:   fakeMeta.Client(),
	}))
	handler := srv.Router()

	// Signup
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/signup", bytes.NewBufferString(`{"email":"o@test.com","password":"password123","name":"Owner"}`))
	handler.ServeHTTP(rec, req)
	var sResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &sResp)
	authHdr := "Bearer " + sResp.Token

	// OAuth start returns auth_url containing signed state
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/oauth/meta/start", nil)
	req.Header.Set("Authorization", authHdr)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("oauth start status=%d body=%s", rec.Code, rec.Body.String())
	}
	var startResp struct {
		AuthURL string `json:"auth_url"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &startResp)
	idx := strings.Index(startResp.AuthURL, "state=")
	if idx < 0 {
		t.Fatalf("missing state in %s", startResp.AuthURL)
	}
	rawState := strings.Split(startResp.AuthURL[idx+6:], "&")[0]

	// OAuth callback exchanges token, encrypts, saves account with expiry, redirects to frontend
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/oauth/meta/callback?code=code123&state="+rawState, nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound || !strings.Contains(rec.Header().Get("Location"), "oauth=success") {
		t.Fatalf("oauth callback status=%d loc=%s", rec.Code, rec.Header().Get("Location"))
	}

	// List accounts returns oauthuser with token_expires_at
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/accounts", nil)
	req.Header.Set("Authorization", authHdr)
	handler.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"oauthuser"`) || !strings.Contains(rec.Body.String(), `"token_expires_at"`) {
		t.Fatalf("expected oauth account with expiry, got %s", rec.Body.String())
	}
	var listAccts struct {
		Accounts []store.Account `json:"accounts"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &listAccts)
	acctID := listAccts.Accounts[0].ID

	// Product CRUD
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/accounts/"+itoa(acctID)+"/products", bytes.NewBufferString(`{"name":"SwiftDL Pro","price":19,"product_link":"https://swiftdl.harshhh.me"}`))
	req.Header.Set("Authorization", authHdr)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create product status=%d body=%s", rec.Code, rec.Body.String())
	}
	var prodResp struct {
		ProductID int64 `json:"product_id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &prodResp)

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/accounts/"+itoa(acctID)+"/products", nil)
	req.Header.Set("Authorization", authHdr)
	handler.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"SwiftDL Pro"`) {
		t.Fatalf("expected product in list, got %s", rec.Body.String())
	}

	// Template CRUD
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/accounts/"+itoa(acctID)+"/dm-templates", bytes.NewBufferString(`{"template_name":"Welcome","message_text":"Hi @{{username}}","is_default":true}`))
	req.Header.Set("Authorization", authHdr)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create template status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/api/accounts/"+itoa(acctID)+"/products/"+itoa(prodResp.ProductID), nil)
	req.Header.Set("Authorization", authHdr)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete product status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Delete account
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/api/accounts/"+itoa(acctID), nil)
	req.Header.Set("Authorization", authHdr)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete account status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func itoa(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
