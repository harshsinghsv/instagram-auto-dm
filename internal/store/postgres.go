package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/lib/pq"

	"instagram-autodm/internal/rules"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *PostgresStore) CreateUser(ctx context.Context, email, passwordHash, name string) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO tbl_app_users (email, password_hash, name)
		VALUES ($1, $2, $3)
		RETURNING id
	`, email, passwordHash, name).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return 0, ErrConflict
		}
		return 0, err
	}
	return id, nil
}

func (s *PostgresStore) GetUserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := s.db.QueryRowContext(ctx, `
		SELECT id, email, password_hash, name, created_at
		FROM tbl_app_users
		WHERE email = $1
	`, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (s *PostgresStore) GetUserByID(ctx context.Context, userID int64) (User, error) {
	var u User
	err := s.db.QueryRowContext(ctx, `
		SELECT id, email, password_hash, name, created_at
		FROM tbl_app_users
		WHERE id = $1
	`, userID).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (s *PostgresStore) ListAccounts(ctx context.Context, userID int64) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, app_user_id, platform_ig_account_id, username, name, platform, token_expires_at, updated_at
		FROM tbl_ig_accounts
		WHERE app_user_id = $1
		ORDER BY id ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Account, 0)
	for rows.Next() {
		var a Account
		var exp sql.NullTime
		if err := rows.Scan(&a.ID, &a.AppUserID, &a.IGBusinessID, &a.Username, &a.Name, &a.Platform, &exp, &a.UpdatedAt); err != nil {
			return nil, err
		}
		if exp.Valid {
			t := exp.Time
			a.TokenExpiresAt = &t
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *PostgresStore) UpsertAccount(ctx context.Context, userID int64, igBusinessID, username, name, encryptedToken string, tokenExpiresAt *time.Time) (int64, error) {
	var exp sql.NullTime
	if tokenExpiresAt != nil {
		exp = sql.NullTime{Time: *tokenExpiresAt, Valid: true}
	}
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO tbl_ig_accounts (app_user_id, platform_ig_account_id, username, name, access_token, platform, token_expires_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'instagram', $6, NOW())
		ON CONFLICT (platform_ig_account_id) DO UPDATE
		SET access_token = EXCLUDED.access_token,
		    username = EXCLUDED.username,
		    name = EXCLUDED.name,
		    token_expires_at = EXCLUDED.token_expires_at,
		    updated_at = NOW()
		WHERE tbl_ig_accounts.app_user_id = $1
		RETURNING id
	`, userID, igBusinessID, username, name, encryptedToken, exp).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrConflict
	}
	return id, err
}

func (s *PostgresStore) DeleteAccount(ctx context.Context, userID, accountID int64) error {
	res, err := s.db.ExecContext(ctx,
		`DELETE FROM tbl_ig_accounts WHERE id = $1 AND app_user_id = $2`, accountID, userID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) UserOwnsAccount(ctx context.Context, userID, accountID int64) (bool, error) {
	var ownerID int64
	err := s.db.QueryRowContext(ctx,
		`SELECT app_user_id FROM tbl_ig_accounts WHERE id = $1`, accountID,
	).Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return ownerID == userID, nil
}

func (s *PostgresStore) FindAccountID(ctx context.Context, platformIGID, routeParam string) (int64, error) {
	var id int64
	if strings.TrimSpace(platformIGID) != "" {
		err := s.db.QueryRowContext(ctx,
			`SELECT id FROM tbl_ig_accounts WHERE platform_ig_account_id = $1`, platformIGID,
		).Scan(&id)
		if err == nil {
			return id, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
	}
	if strings.TrimSpace(routeParam) != "" {
		err := s.db.QueryRowContext(ctx,
			`SELECT id FROM tbl_ig_accounts WHERE id::text = $1 OR platform_ig_account_id = $1`, routeParam,
		).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return id, err
	}
	return 0, ErrNotFound
}

func (s *PostgresStore) GetAccountToken(ctx context.Context, accountID int64) (string, error) {
	var token string
	err := s.db.QueryRowContext(ctx,
		`SELECT access_token FROM tbl_ig_accounts WHERE id = $1`, accountID,
	).Scan(&token)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return token, err
}

func (s *PostgresStore) ListProducts(ctx context.Context, accountID int64) ([]Product, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, ig_account_id, name, description, price, image_url, product_link
		FROM tbl_products
		WHERE ig_account_id = $1
		ORDER BY id DESC
	`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Product, 0)
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.IGAccountID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.ProductLink); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *PostgresStore) CreateProduct(ctx context.Context, p Product) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO tbl_products (ig_account_id, name, description, price, image_url, product_link)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, p.IGAccountID, p.Name, p.Description, p.Price, p.ImageURL, p.ProductLink).Scan(&id)
	return id, err
}

func (s *PostgresStore) UpdateProduct(ctx context.Context, p Product) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE tbl_products
		SET name = $3, description = $4, price = $5, image_url = $6, product_link = $7
		WHERE id = $1 AND ig_account_id = $2
	`, p.ID, p.IGAccountID, p.Name, p.Description, p.Price, p.ImageURL, p.ProductLink)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) DeleteProduct(ctx context.Context, accountID, productID int64) error {
	res, err := s.db.ExecContext(ctx,
		`DELETE FROM tbl_products WHERE id = $1 AND ig_account_id = $2`, productID, accountID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) ListDMTemplates(ctx context.Context, accountID int64) ([]DMTemplate, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, ig_account_id, product_id, template_name, message_text,
		       include_download_link, download_link, include_product_info, is_default
		FROM tbl_dm_templates
		WHERE ig_account_id = $1
		ORDER BY is_default DESC, id DESC
	`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]DMTemplate, 0)
	for rows.Next() {
		var t DMTemplate
		var prodID sql.NullInt64
		if err := rows.Scan(
			&t.ID, &t.IGAccountID, &prodID, &t.TemplateName, &t.MessageText,
			&t.IncludeDownloadLink, &t.DownloadLink, &t.IncludeProductInfo, &t.IsDefault,
		); err != nil {
			return nil, err
		}
		if prodID.Valid {
			v := prodID.Int64
			t.ProductID = &v
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *PostgresStore) CreateDMTemplate(ctx context.Context, t DMTemplate) (int64, error) {
	var prodID sql.NullInt64
	if t.ProductID != nil {
		prodID = sql.NullInt64{Int64: *t.ProductID, Valid: true}
	}
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO tbl_dm_templates (
			ig_account_id, product_id, template_name, message_text,
			include_download_link, download_link, include_product_info, is_default
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`, t.IGAccountID, prodID, t.TemplateName, t.MessageText,
		t.IncludeDownloadLink, t.DownloadLink, t.IncludeProductInfo, t.IsDefault).Scan(&id)
	return id, err
}

func (s *PostgresStore) UpdateDMTemplate(ctx context.Context, t DMTemplate) error {
	var prodID sql.NullInt64
	if t.ProductID != nil {
		prodID = sql.NullInt64{Int64: *t.ProductID, Valid: true}
	}
	res, err := s.db.ExecContext(ctx, `
		UPDATE tbl_dm_templates
		SET product_id = $3, template_name = $4, message_text = $5,
		    include_download_link = $6, download_link = $7, include_product_info = $8, is_default = $9
		WHERE id = $1 AND ig_account_id = $2
	`, t.ID, t.IGAccountID, prodID, t.TemplateName, t.MessageText,
		t.IncludeDownloadLink, t.DownloadLink, t.IncludeProductInfo, t.IsDefault)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) DeleteDMTemplate(ctx context.Context, accountID, templateID int64) error {
	res, err := s.db.ExecContext(ctx,
		`DELETE FROM tbl_dm_templates WHERE id = $1 AND ig_account_id = $2`, templateID, accountID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) ListRules(ctx context.Context, accountID int64) ([]rules.Rule, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, ig_account_id, name, post_id, match_mode, keywords, dm_message,
		       public_reply_text, link_url, tracked_slug, delay_seconds, cooldown_hours, priority, enabled
		FROM automation_rules
		WHERE ig_account_id = $1
		ORDER BY priority DESC, id ASC
	`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]rules.Rule, 0)
	for rows.Next() {
		var rl rules.Rule
		var mode string
		if err := rows.Scan(
			&rl.ID, &rl.IGAccountID, &rl.Name, &rl.PostID, &mode, pq.Array(&rl.Keywords),
			&rl.DMMessage, &rl.PublicReplyText, &rl.LinkURL, &rl.TrackedSlug,
			&rl.DelaySeconds, &rl.CooldownHours, &rl.Priority, &rl.Enabled,
		); err != nil {
			return nil, err
		}
		rl.MatchMode = rules.MatchMode(mode)
		out = append(out, rl)
	}
	return out, rows.Err()
}

func (s *PostgresStore) CreateRule(ctx context.Context, r rules.Rule) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO automation_rules (
			ig_account_id, name, post_id, match_mode, keywords, dm_message,
			public_reply_text, link_url, tracked_slug, delay_seconds, cooldown_hours, priority, enabled
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id
	`,
		r.IGAccountID, r.Name, r.PostID, string(r.MatchMode), pq.Array(r.Keywords),
		r.DMMessage, r.PublicReplyText, r.LinkURL, r.TrackedSlug,
		r.DelaySeconds, r.CooldownHours, r.Priority, r.Enabled,
	).Scan(&id)
	return id, err
}

func (s *PostgresStore) UpdateRule(ctx context.Context, r rules.Rule) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE automation_rules
		SET name = $3,
		    post_id = $4,
		    match_mode = $5,
		    keywords = $6,
		    dm_message = $7,
		    public_reply_text = $8,
		    link_url = $9,
		    delay_seconds = $10,
		    cooldown_hours = $11,
		    priority = $12,
		    enabled = $13,
		    updated_at = NOW()
		WHERE id = $1 AND ig_account_id = $2
	`,
		r.ID, r.IGAccountID, r.Name, r.PostID, string(r.MatchMode), pq.Array(r.Keywords),
		r.DMMessage, r.PublicReplyText, r.LinkURL, r.DelaySeconds, r.CooldownHours, r.Priority, r.Enabled,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) DeleteRule(ctx context.Context, accountID, ruleID int64) error {
	res, err := s.db.ExecContext(ctx,
		`DELETE FROM automation_rules WHERE id = $1 AND ig_account_id = $2`, ruleID, accountID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) CreateTrackedLink(ctx context.Context, accountID int64, slug, targetURL string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO tracked_links (ig_account_id, slug, target_url)
		VALUES ($1, $2, $3)
	`, accountID, slug, targetURL)
	return err
}

func (s *PostgresStore) ClickTrackedLink(ctx context.Context, slug string) (string, error) {
	var targetURL string
	err := s.db.QueryRowContext(ctx, `
		UPDATE tracked_links
		SET click_count = click_count + 1,
		    last_clicked_at = NOW()
		WHERE slug = $1
		RETURNING target_url
	`, slug).Scan(&targetURL)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return targetURL, err
}

func (s *PostgresStore) IsInCooldown(ctx context.Context, userID, postID string, cooldownHours int) (bool, error) {
	if cooldownHours <= 0 {
		return false, nil
	}
	cutoff := time.Now().UTC().Add(-time.Duration(cooldownHours) * time.Hour)
	var exists bool
	err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM dm_logs
			WHERE user_id = $1 AND post_id = $2 AND status = 'sent' AND sent_at >= $3
		)
	`, userID, postID, cutoff).Scan(&exists)
	return exists, err
}

func (s *PostgresStore) EnqueueJob(ctx context.Context, p EnqueueParams) (bool, error) {
	if p.MaxAttempts <= 0 {
		p.MaxAttempts = 4
	}
	var acctID sql.NullInt64
	if p.IGAccountID != nil {
		acctID = sql.NullInt64{Int64: *p.IGAccountID, Valid: true}
	}
	var ruleID sql.NullInt64
	if p.RuleID != nil {
		ruleID = sql.NullInt64{Int64: *p.RuleID, Valid: true}
	}

	res, err := s.db.ExecContext(ctx, `
		INSERT INTO dm_jobs (
			ig_account_id, rule_id, platform_ig_id, user_id, username,
			post_id, comment_id, comment_text, dm_message, public_reply_text,
			status, attempts, max_attempts, run_after
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'pending', 0, $11, $12)
		ON CONFLICT DO NOTHING
	`,
		acctID, ruleID, p.PlatformIGID, p.UserID, p.Username,
		p.PostID, p.CommentID, p.CommentText, p.DMMessage, p.PublicReplyText,
		p.MaxAttempts, p.RunAfter,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *PostgresStore) RecoverStaleJobs(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoff := time.Now().UTC().Add(-olderThan)
	res, err := s.db.ExecContext(ctx, `
		UPDATE dm_jobs
		SET status = 'pending', locked_at = NULL, updated_at = NOW()
		WHERE status = 'processing' AND locked_at < $1
	`, cutoff)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *PostgresStore) ClaimNextJob(ctx context.Context) (Job, bool, error) {
	var j Job
	var acctID, ruleID sql.NullInt64
	err := s.db.QueryRowContext(ctx, `
		WITH next_job AS (
			SELECT id
			FROM dm_jobs
			WHERE status = 'pending' AND run_after <= NOW()
			ORDER BY run_after ASC, id ASC
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		UPDATE dm_jobs j
		SET status = 'processing',
			attempts = j.attempts + 1,
			locked_at = NOW(),
			updated_at = NOW()
		FROM next_job
		WHERE j.id = next_job.id
		RETURNING j.id, j.ig_account_id, j.rule_id, j.platform_ig_id, j.user_id, j.username,
		          j.post_id, j.comment_id, j.comment_text, j.dm_message, j.public_reply_text,
		          j.attempts, j.max_attempts
	`).Scan(
		&j.ID, &acctID, &ruleID, &j.PlatformIGID, &j.UserID, &j.Username,
		&j.PostID, &j.CommentID, &j.CommentText, &j.DMMessage, &j.PublicReplyText,
		&j.Attempts, &j.MaxAttempts,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, err
	}
	if acctID.Valid {
		v := acctID.Int64
		j.IGAccountID = &v
	}
	if ruleID.Valid {
		v := ruleID.Int64
		j.RuleID = &v
	}
	return j, true, nil
}

func (s *PostgresStore) RescheduleJob(ctx context.Context, jobID int64, runAfter time.Time, lastErr string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE dm_jobs
		SET status = 'pending', run_after = $2, locked_at = NULL, last_error = $3, updated_at = NOW()
		WHERE id = $1
	`, jobID, runAfter, lastErr)
	return err
}

func (s *PostgresStore) CompleteJob(ctx context.Context, job Job, mode, status, errMsg string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE dm_jobs
		SET status = $2, locked_at = NULL, last_error = $3, updated_at = NOW()
		WHERE id = $1
	`, job.ID, status, errMsg); err != nil {
		_ = tx.Rollback()
		return err
	}

	var acctID, ruleID sql.NullInt64
	if job.IGAccountID != nil {
		acctID = sql.NullInt64{Int64: *job.IGAccountID, Valid: true}
	}
	if job.RuleID != nil {
		ruleID = sql.NullInt64{Int64: *job.RuleID, Valid: true}
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO dm_logs (
			job_id, ig_account_id, rule_id, user_id, username, post_id, comment_id,
			delivery_mode, status, retry_count, error_message, sent_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
	`,
		job.ID, acctID, ruleID, job.UserID, job.Username, job.PostID, job.CommentID,
		mode, status, job.Attempts, errMsg,
	); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *PostgresStore) RetryFailedJob(ctx context.Context, userID, jobID int64) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE dm_jobs j
		SET status = 'pending',
		    run_after = NOW(),
		    attempts = 0,
		    locked_at = NULL,
		    last_error = '',
		    updated_at = NOW()
		FROM tbl_ig_accounts a
		WHERE j.id = $1 AND j.ig_account_id = a.id AND a.app_user_id = $2 AND j.status = 'failed'
	`, jobID, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) GetQueueStats(ctx context.Context) (QueueStats, error) {
	var qs QueueStats
	err := s.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE status = 'pending'),
			COUNT(*) FILTER (WHERE status = 'processing'),
			COUNT(*) FILTER (WHERE status = 'failed')
		FROM dm_jobs
	`).Scan(&qs.Pending, &qs.Processing, &qs.Failed)
	return qs, err
}

func (s *PostgresStore) GetAnalytics(ctx context.Context, userID int64) (AnalyticsSummary, error) {
	var a AnalyticsSummary
	a.TopPosts = make([]PostStat, 0)

	err := s.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE l.status = 'sent'),
			COUNT(*) FILTER (WHERE l.status = 'failed'),
			COUNT(*) FILTER (WHERE l.status = 'sent' AND l.sent_at > NOW() - INTERVAL '24 hours')
		FROM dm_logs l
		JOIN tbl_ig_accounts ac ON ac.id = l.ig_account_id
		WHERE ac.app_user_id = $1
	`, userID).Scan(&a.TotalSent, &a.TotalFailed, &a.Last24Hours)
	if err != nil {
		return a, err
	}

	_ = s.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(t.click_count), 0)
		FROM tracked_links t
		JOIN tbl_ig_accounts ac ON ac.id = t.ig_account_id
		WHERE ac.app_user_id = $1
	`, userID).Scan(&a.TotalClicks)

	if total := a.TotalSent + a.TotalFailed; total > 0 {
		a.SuccessRate = float64(a.TotalSent) / float64(total) * 100.0
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT l.post_id, COUNT(*) AS cnt
		FROM dm_logs l
		JOIN tbl_ig_accounts ac ON ac.id = l.ig_account_id
		WHERE ac.app_user_id = $1
		GROUP BY l.post_id
		ORDER BY cnt DESC
		LIMIT 5
	`, userID)
	if err != nil {
		return a, err
	}
	defer rows.Close()

	for rows.Next() {
		var ps PostStat
		if err := rows.Scan(&ps.PostID, &ps.DMCount); err != nil {
			return a, err
		}
		a.TopPosts = append(a.TopPosts, ps)
	}
	return a, rows.Err()
}

func (s *PostgresStore) ListLogs(ctx context.Context, userID int64, limit int) ([]LogItem, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT l.id, l.job_id, l.post_id, l.comment_id, l.user_id, l.username,
		       l.delivery_mode, l.status, l.retry_count, l.error_message, l.sent_at
		FROM dm_logs l
		JOIN tbl_ig_accounts a ON a.id = l.ig_account_id
		WHERE a.app_user_id = $1
		ORDER BY l.sent_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]LogItem, 0)
	for rows.Next() {
		var it LogItem
		var jobID sql.NullInt64
		if err := rows.Scan(
			&it.ID, &jobID, &it.PostID, &it.CommentID, &it.UserID, &it.Username,
			&it.DeliveryMode, &it.Status, &it.RetryCount, &it.ErrorMessage, &it.SentAt,
		); err != nil {
			return nil, err
		}
		if jobID.Valid {
			v := jobID.Int64
			it.JobID = &v
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return strings.Contains(strings.ToLower(err.Error()), "duplicate")
}
