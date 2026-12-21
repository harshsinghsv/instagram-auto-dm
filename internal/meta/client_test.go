package meta

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendPrivateReplyPayload(t *testing.T) {
	var gotPath, gotAuth string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"message_id":"mid_123"}`))
	}))
	defer srv.Close()

	c := NewClient("v22.0")
	c.BaseURL = srv.URL

	mid, err := c.SendPrivateReply(context.Background(), "ig_99", "tok_abc", "cmt_55", "Here you go!")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mid != "mid_123" {
		t.Fatalf("got mid=%q, want mid_123", mid)
	}
	if gotPath != "/v22.0/ig_99/messages" {
		t.Fatalf("unexpected path: %s", gotPath)
	}
	if gotAuth != "Bearer tok_abc" {
		t.Fatalf("unexpected auth header: %s", gotAuth)
	}
	rec, _ := gotBody["recipient"].(map[string]any)
	if rec["comment_id"] != "cmt_55" {
		t.Fatalf("expected recipient.comment_id=cmt_55, got %#v", gotBody)
	}
}

func TestReplyToComment(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"rep_42"}`))
	}))
	defer srv.Close()

	c := NewClient("v22.0")
	c.BaseURL = srv.URL

	id, err := c.ReplyToComment(context.Background(), "tok", "cmt_7", "Check your DMs!")
	if err != nil || id != "rep_42" || gotPath != "/v22.0/cmt_7/replies" {
		t.Fatalf("unexpected result: id=%q path=%q err=%v", id, gotPath, err)
	}
}

func TestErrorClassification(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		body      string
		retryable bool
	}{
		{"expired token 190", 401, `{"error":{"code":190,"message":"Invalid OAuth access token"}}`, false},
		{"permission window 10", 403, `{"error":{"code":10,"error_subcode":2534022,"message":"24h window"}}`, false},
		{"rate limit 613", 429, `{"error":{"code":613,"message":"Calls limit reached"}}`, true},
		{"server 503", 503, `{"error":{"message":"temporarily unavailable"}}`, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			c := NewClient("v22.0")
			c.BaseURL = srv.URL

			_, err := c.SendPrivateReply(context.Background(), "ig", "tok", "cmt", "hi")
			if err == nil {
				t.Fatal("expected error")
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T (%v)", err, err)
			}
			if apiErr.Retryable != tc.retryable {
				t.Fatalf("retryable=%v, want %v (err=%v)", apiErr.Retryable, tc.retryable, apiErr)
			}
			if !strings.Contains(apiErr.Error(), "meta_api_") {
				t.Fatalf("unexpected error string: %s", apiErr.Error())
			}
		})
	}
}
