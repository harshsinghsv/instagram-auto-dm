package meta

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// APIError represents a structured Meta Graph API failure with retry classification.
type APIError struct {
	StatusCode int
	Code       int
	Subcode    int
	Message    string
	Retryable  bool
}

func (e *APIError) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("meta_api_%d (code=%d subcode=%d): %s", e.StatusCode, e.Code, e.Subcode, e.Message)
	}
	return fmt.Sprintf("meta_api_%d: %s", e.StatusCode, e.Message)
}

// Client wraps the Instagram Graph API (default v22.0) with Private Replies and comment auto-replies.
type Client struct {
	BaseURL string
	Version string
	HTTP    *http.Client
}

func NewClient(version string) *Client {
	v := strings.TrimSpace(version)
	if v == "" {
		v = "v22.0"
	}
	return &Client{
		BaseURL: "https://graph.instagram.com",
		Version: v,
		HTTP: &http.Client{
			Timeout: 12 * time.Second,
		},
	}
}

// SendPrivateReply uses Meta's official Private Replies API (recipient: { comment_id }).
// Unlike recipient: { id }, this works even when the commenter has NOT messaged you in the last 24h.
func (c *Client) SendPrivateReply(ctx context.Context, igUserID, accessToken, commentID, message string) (string, error) {
	endpoint := fmt.Sprintf("%s/%s/%s/messages", c.BaseURL, c.Version, url.PathEscape(igUserID))
	payload := map[string]any{
		"recipient": map[string]string{
			"comment_id": commentID,
		},
		"message": map[string]string{
			"text": message,
		},
	}
	return c.postMessage(ctx, endpoint, accessToken, payload)
}

// SendDirectMessage sends a standard DM within an active 24-hour messaging window.
func (c *Client) SendDirectMessage(ctx context.Context, igUserID, accessToken, recipientID, message string) (string, error) {
	endpoint := fmt.Sprintf("%s/%s/%s/messages", c.BaseURL, c.Version, url.PathEscape(igUserID))
	payload := map[string]any{
		"recipient": map[string]string{
			"id": recipientID,
		},
		"message": map[string]string{
			"text": message,
		},
	}
	return c.postMessage(ctx, endpoint, accessToken, payload)
}

// ReplyToComment posts a public reply under the triggering comment (e.g., "Check your DMs!").
func (c *Client) ReplyToComment(ctx context.Context, accessToken, commentID, message string) (string, error) {
	endpoint := fmt.Sprintf("%s/%s/%s/replies", c.BaseURL, c.Version, url.PathEscape(commentID))
	payload := map[string]string{
		"message": message,
	}
	return c.postMessage(ctx, endpoint, accessToken, payload)
}

func (c *Client) postMessage(ctx context.Context, endpoint, accessToken string, payload any) (string, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal meta payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("build meta request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", &APIError{StatusCode: 0, Message: err.Error(), Retryable: true}
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var okResp struct {
			ID        string `json:"id"`
			MessageID string `json:"message_id"`
		}
		_ = json.Unmarshal(raw, &okResp)
		if okResp.MessageID != "" {
			return okResp.MessageID, nil
		}
		return okResp.ID, nil
	}

	return "", parseAPIError(resp.StatusCode, raw)
}

func parseAPIError(status int, raw []byte) *APIError {
	apiErr := &APIError{
		StatusCode: status,
		Message:    strings.TrimSpace(string(raw)),
		Retryable:  status == http.StatusTooManyRequests || status >= 500,
	}

	var parsed struct {
		Error struct {
			Message string `json:"message"`
			Code    int    `json:"code"`
			Subcode int    `json:"error_subcode"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &parsed); err == nil && parsed.Error.Message != "" {
		apiErr.Code = parsed.Error.Code
		apiErr.Subcode = parsed.Error.Subcode
		apiErr.Message = parsed.Error.Message

		// Classify Meta's common permanent errors so we never burn retries pointlessly.
		switch parsed.Error.Code {
		case 190: // OAuth token expired/invalid
			apiErr.Retryable = false
		case 10: // Permission or 24h messaging window error
			apiErr.Retryable = false
		case 4, 17, 32, 613: // Meta rate limits
			apiErr.Retryable = true
		}
	}

	return apiErr
}
