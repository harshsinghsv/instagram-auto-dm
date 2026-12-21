package meta

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OAuthScopes are the minimum Meta permissions needed for comment webhooks and Private Replies.
var OAuthScopes = []string{
	"instagram_basic",
	"instagram_manage_comments",
	"instagram_manage_messages",
	"pages_show_list",
	"pages_read_engagement",
}

type OAuthConfig struct {
	AppID        string
	AppSecret    string
	RedirectURI  string
	GraphVersion string
	DialogBase   string
	GraphBase    string
	HTTPClient   *http.Client
}

type IGProfile struct {
	ID       string
	Username string
	Name     string
}

type OAuthClient struct {
	cfg OAuthConfig
}

func NewOAuthClient(cfg OAuthConfig) *OAuthClient {
	if cfg.GraphVersion == "" {
		cfg.GraphVersion = "v22.0"
	}
	if cfg.DialogBase == "" {
		cfg.DialogBase = "https://www.facebook.com"
	}
	if cfg.GraphBase == "" {
		cfg.GraphBase = "https://graph.facebook.com"
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 15 * time.Second}
	}
	cfg.DialogBase = strings.TrimRight(cfg.DialogBase, "/")
	cfg.GraphBase = strings.TrimRight(cfg.GraphBase, "/")
	return &OAuthClient{cfg: cfg}
}

func (o *OAuthClient) Enabled() bool {
	return o.cfg.AppID != "" && o.cfg.AppSecret != "" && o.cfg.RedirectURI != ""
}

func (o *OAuthClient) BuildAuthURL(state string) string {
	v := url.Values{}
	v.Set("client_id", o.cfg.AppID)
	v.Set("redirect_uri", o.cfg.RedirectURI)
	v.Set("scope", strings.Join(OAuthScopes, ","))
	v.Set("response_type", "code")
	v.Set("state", state)
	return fmt.Sprintf("%s/%s/dialog/oauth?%s", o.cfg.DialogBase, o.cfg.GraphVersion, v.Encode())
}

func (o *OAuthClient) ExchangeCode(ctx context.Context, code string) (string, error) {
	v := url.Values{}
	v.Set("client_id", o.cfg.AppID)
	v.Set("client_secret", o.cfg.AppSecret)
	v.Set("redirect_uri", o.cfg.RedirectURI)
	v.Set("code", code)
	endpoint := fmt.Sprintf("%s/%s/oauth/access_token?%s", o.cfg.GraphBase, o.cfg.GraphVersion, v.Encode())

	var resp struct {
		AccessToken string `json:"access_token"`
	}
	if err := o.getJSON(ctx, endpoint, &resp); err != nil {
		return "", fmt.Errorf("oauth code exchange: %w", err)
	}
	if resp.AccessToken == "" {
		return "", fmt.Errorf("oauth code exchange returned empty access_token")
	}
	return resp.AccessToken, nil
}

func (o *OAuthClient) ExchangeLongLived(ctx context.Context, shortToken string) (string, *time.Time, error) {
	v := url.Values{}
	v.Set("grant_type", "fb_exchange_token")
	v.Set("client_id", o.cfg.AppID)
	v.Set("client_secret", o.cfg.AppSecret)
	v.Set("fb_exchange_token", shortToken)
	endpoint := fmt.Sprintf("%s/%s/oauth/access_token?%s", o.cfg.GraphBase, o.cfg.GraphVersion, v.Encode())

	var resp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := o.getJSON(ctx, endpoint, &resp); err != nil {
		return "", nil, fmt.Errorf("oauth long-lived exchange: %w", err)
	}
	if resp.AccessToken == "" {
		return "", nil, fmt.Errorf("oauth long-lived exchange returned empty access_token")
	}
	var expiresAt *time.Time
	if resp.ExpiresIn > 0 {
		t := time.Now().UTC().Add(time.Duration(resp.ExpiresIn) * time.Second)
		expiresAt = &t
	}
	return resp.AccessToken, expiresAt, nil
}

func (o *OAuthClient) FetchIGBusinessProfile(ctx context.Context, accessToken string) (IGProfile, error) {
	v := url.Values{}
	v.Set("fields", "instagram_business_account{id,username,name}")
	v.Set("access_token", accessToken)
	endpoint := fmt.Sprintf("%s/%s/me/accounts?%s", o.cfg.GraphBase, o.cfg.GraphVersion, v.Encode())

	var resp struct {
		Data []struct {
			IG *struct {
				ID       string `json:"id"`
				Username string `json:"username"`
				Name     string `json:"name"`
			} `json:"instagram_business_account"`
		} `json:"data"`
	}
	if err := o.getJSON(ctx, endpoint, &resp); err != nil {
		return IGProfile{}, fmt.Errorf("fetch ig business account: %w", err)
	}
	for _, page := range resp.Data {
		if page.IG != nil && page.IG.ID != "" {
			return IGProfile{
				ID:       page.IG.ID,
				Username: page.IG.Username,
				Name:     page.IG.Name,
			}, nil
		}
	}
	return IGProfile{}, fmt.Errorf("no Instagram Business account is linked to your Meta Pages")
}

func (o *OAuthClient) getJSON(ctx context.Context, endpoint string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := o.cfg.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("meta oauth http %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.Unmarshal(body, dst)
}
