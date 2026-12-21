package store

import (
	"context"
	"errors"
	"time"

	"instagram-autodm/internal/rules"
)

var (
	ErrNotFound  = errors.New("record not found")
	ErrConflict  = errors.New("record conflict")
	ErrForbidden = errors.New("forbidden")
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Name         string
	CreatedAt    time.Time
}

type Account struct {
	ID             int64      `json:"id"`
	AppUserID      int64      `json:"-"`
	IGBusinessID   string     `json:"ig_business_id"`
	Username       string     `json:"username"`
	Name           string     `json:"name"`
	AccessToken    string     `json:"-"`
	Platform       string     `json:"platform"`
	TokenExpiresAt *time.Time `json:"token_expires_at,omitempty"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type Product struct {
	ID          int64   `json:"id"`
	IGAccountID int64   `json:"ig_account_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"image_url"`
	ProductLink string  `json:"product_link"`
}

type DMTemplate struct {
	ID                  int64  `json:"id"`
	IGAccountID         int64  `json:"ig_account_id"`
	ProductID           *int64 `json:"product_id,omitempty"`
	TemplateName        string `json:"template_name"`
	MessageText         string `json:"message_text"`
	IncludeDownloadLink bool   `json:"include_download_link"`
	DownloadLink        string `json:"download_link"`
	IncludeProductInfo  bool   `json:"include_product_info"`
	IsDefault           bool   `json:"is_default"`
}

type Job struct {
	ID              int64
	IGAccountID     *int64
	RuleID          *int64
	PlatformIGID    string
	UserID          string
	Username        string
	PostID          string
	CommentID       string
	CommentText     string
	DMMessage       string
	PublicReplyText string
	Attempts        int
	MaxAttempts     int
}

type EnqueueParams struct {
	IGAccountID     *int64
	RuleID          *int64
	PlatformIGID    string
	UserID          string
	Username        string
	PostID          string
	CommentID       string
	CommentText     string
	DMMessage       string
	PublicReplyText string
	RunAfter        time.Time
	MaxAttempts     int
}

type LogItem struct {
	ID           int64     `json:"id"`
	JobID        *int64    `json:"job_id,omitempty"`
	PostID       string    `json:"post_id"`
	CommentID    string    `json:"comment_id"`
	UserID       string    `json:"user_id"`
	Username     string    `json:"username"`
	DeliveryMode string    `json:"delivery_mode"`
	Status       string    `json:"status"`
	RetryCount   int       `json:"retry_count"`
	ErrorMessage string    `json:"error_message"`
	SentAt       time.Time `json:"sent_at"`
}

type PostStat struct {
	PostID  string `json:"post_id"`
	DMCount int64  `json:"dm_count"`
}

type AnalyticsSummary struct {
	TotalSent   int64      `json:"total_sent"`
	TotalFailed int64      `json:"total_failed"`
	SuccessRate float64    `json:"success_rate"`
	Last24Hours int64      `json:"last_24_hours"`
	TotalClicks int64      `json:"total_clicks"`
	TopPosts    []PostStat `json:"top_posts"`
}

type QueueStats struct {
	Pending    int64 `json:"queue_pending"`
	Processing int64 `json:"queue_active"`
	Failed     int64 `json:"queue_failed"`
}

// Store defines the complete persistence boundary so API handlers and queue workers
// remain cleanly decoupled from SQL and fully unit-testable with fakes.
type Store interface {
	Ping(ctx context.Context) error

	// Users
	CreateUser(ctx context.Context, email, passwordHash, name string) (int64, error)
	GetUserByEmail(ctx context.Context, email string) (User, error)
	GetUserByID(ctx context.Context, userID int64) (User, error)

	// Accounts
	ListAccounts(ctx context.Context, userID int64) ([]Account, error)
	UpsertAccount(ctx context.Context, userID int64, igBusinessID, username, name, encryptedToken string, tokenExpiresAt *time.Time) (int64, error)
	DeleteAccount(ctx context.Context, userID, accountID int64) error
	UserOwnsAccount(ctx context.Context, userID, accountID int64) (bool, error)
	FindAccountID(ctx context.Context, platformIGID, routeParam string) (int64, error)
	GetAccountToken(ctx context.Context, accountID int64) (string, error)

	// Products & templates
	ListProducts(ctx context.Context, accountID int64) ([]Product, error)
	CreateProduct(ctx context.Context, p Product) (int64, error)
	UpdateProduct(ctx context.Context, p Product) error
	DeleteProduct(ctx context.Context, accountID, productID int64) error
	ListDMTemplates(ctx context.Context, accountID int64) ([]DMTemplate, error)
	CreateDMTemplate(ctx context.Context, t DMTemplate) (int64, error)
	UpdateDMTemplate(ctx context.Context, t DMTemplate) error
	DeleteDMTemplate(ctx context.Context, accountID, templateID int64) error

	// Rules & tracked links
	ListRules(ctx context.Context, accountID int64) ([]rules.Rule, error)
	CreateRule(ctx context.Context, r rules.Rule) (int64, error)
	UpdateRule(ctx context.Context, r rules.Rule) error
	DeleteRule(ctx context.Context, accountID, ruleID int64) error
	CreateTrackedLink(ctx context.Context, accountID int64, slug, targetURL string) error
	ClickTrackedLink(ctx context.Context, slug string) (string, error)

	// Durable job queue & cooldowns
	IsInCooldown(ctx context.Context, userID, postID string, cooldownHours int) (bool, error)
	EnqueueJob(ctx context.Context, p EnqueueParams) (bool, error)
	RecoverStaleJobs(ctx context.Context, olderThan time.Duration) (int64, error)
	ClaimNextJob(ctx context.Context) (Job, bool, error)
	RescheduleJob(ctx context.Context, jobID int64, runAfter time.Time, lastErr string) error
	CompleteJob(ctx context.Context, job Job, mode, status, errMsg string) error
	RetryFailedJob(ctx context.Context, userID, jobID int64) error

	// Observability
	GetQueueStats(ctx context.Context) (QueueStats, error)
	GetAnalytics(ctx context.Context, userID int64) (AnalyticsSummary, error)
	ListLogs(ctx context.Context, userID int64, limit int) ([]LogItem, error)
}
