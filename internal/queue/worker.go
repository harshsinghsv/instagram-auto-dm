package queue

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"instagram-autodm/internal/config"
	"instagram-autodm/internal/crypto"
	"instagram-autodm/internal/meta"
	"instagram-autodm/internal/ratelimit"
	"instagram-autodm/internal/store"
)

// WorkerPool polls store.Store across multiple concurrent workers.
// Delayed jobs never block other users, and jobs survive process restarts.
type WorkerPool struct {
	store   store.Store
	meta    *meta.Client
	cipher  *crypto.TokenCipher
	limiter *ratelimit.SlidingWindow
	cfg     config.Config
	log     *slog.Logger
	wg      sync.WaitGroup
}

func NewWorkerPool(
	st store.Store,
	metaClient *meta.Client,
	cipher *crypto.TokenCipher,
	limiter *ratelimit.SlidingWindow,
	cfg config.Config,
	logger *slog.Logger,
) *WorkerPool {
	if logger == nil {
		logger = slog.Default()
	}
	return &WorkerPool{
		store:   st,
		meta:    metaClient,
		cipher:  cipher,
		limiter: limiter,
		cfg:     cfg,
		log:     logger,
	}
}

func (wp *WorkerPool) Start(ctx context.Context) {
	if recovered, err := wp.store.RecoverStaleJobs(ctx, 2*time.Minute); err == nil && recovered > 0 {
		wp.log.Info("recovered stale processing jobs", "count", recovered)
	}

	for i := 0; i < wp.cfg.WorkerCount; i++ {
		wp.wg.Add(1)
		go wp.runLoop(ctx, i+1)
	}
	wp.log.Info("worker pool started", "workers", wp.cfg.WorkerCount)
}

func (wp *WorkerPool) Wait() {
	wp.wg.Wait()
}

func (wp *WorkerPool) runLoop(ctx context.Context, workerID int) {
	defer wp.wg.Done()
	ticker := time.NewTicker(wp.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		job, ok, err := wp.store.ClaimNextJob(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			wp.log.Error("claim job failed", "worker", workerID, "err", err)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			continue
		}

		if !ok {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			continue
		}

		wp.ProcessJob(ctx, workerID, job)
	}
}

// ProcessJob executes a single claimed job (exported for clean unit testing).
func (wp *WorkerPool) ProcessJob(ctx context.Context, workerID int, job store.Job) {
	log := wp.log.With("worker", workerID, "job_id", job.ID, "post_id", job.PostID, "user", job.Username)

	if !wp.limiter.Allow(job.PlatformIGID) {
		_ = wp.store.RescheduleJob(ctx, job.ID, time.Now().UTC().Add(15*time.Second), "rate_limited_locally")
		log.Warn("job rescheduled due to local rate limit")
		return
	}

	token, err := wp.resolveToken(ctx, job)
	if err != nil {
		_ = wp.store.CompleteJob(ctx, job, "private_reply", "failed", err.Error())
		log.Error("token resolution failed", "err", err)
		return
	}

	mode := "private_reply"
	var sendErr error
	if job.CommentID != "" {
		_, sendErr = wp.meta.SendPrivateReply(ctx, job.PlatformIGID, token, job.CommentID, job.DMMessage)
	} else {
		mode = "direct_message"
		_, sendErr = wp.meta.SendDirectMessage(ctx, job.PlatformIGID, token, job.UserID, job.DMMessage)
	}

	if sendErr != nil {
		var apiErr *meta.APIError
		retryable := true
		if errors.As(sendErr, &apiErr) {
			retryable = apiErr.Retryable
		}

		if retryable && job.Attempts < job.MaxAttempts {
			backoff := wp.cfg.RetryBackoffBase * time.Duration(1<<uint(job.Attempts-1))
			if backoff > 5*time.Minute {
				backoff = 5 * time.Minute
			}
			_ = wp.store.RescheduleJob(ctx, job.ID, time.Now().UTC().Add(backoff), sendErr.Error())
			log.Warn("job delivery failed; retrying", "attempt", job.Attempts, "backoff", backoff.String(), "err", sendErr)
			return
		}

		_ = wp.store.CompleteJob(ctx, job, mode, "failed", sendErr.Error())
		log.Error("job permanently failed", "mode", mode, "err", sendErr)
		return
	}

	// Best-effort public reply under the triggering comment.
	if job.PublicReplyText != "" && job.CommentID != "" {
		if _, err := wp.meta.ReplyToComment(ctx, token, job.CommentID, job.PublicReplyText); err != nil {
			log.Warn("public comment reply failed", "err", err)
		}
	}

	_ = wp.store.CompleteJob(ctx, job, mode, "sent", "")
	log.Info("job delivered", "mode", mode)
}

func (wp *WorkerPool) resolveToken(ctx context.Context, job store.Job) (string, error) {
	var rawToken string
	if job.IGAccountID != nil {
		tok, err := wp.store.GetAccountToken(ctx, *job.IGAccountID)
		if err != nil {
			return "", err
		}
		rawToken = tok
	} else if wp.cfg.DefaultAccessToken != "" {
		rawToken = wp.cfg.DefaultAccessToken
	} else {
		return "", errors.New("no Instagram access token available for job")
	}
	return wp.cipher.Decrypt(rawToken)
}
