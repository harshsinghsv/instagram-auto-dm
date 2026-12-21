-- 001_init.sql: Initial production schema for Instagram Auto-DM

CREATE TABLE IF NOT EXISTS tbl_app_users (
	id SERIAL PRIMARY KEY,
	email VARCHAR(255) UNIQUE NOT NULL,
	password_hash TEXT NOT NULL,
	name VARCHAR(255) NOT NULL DEFAULT '',
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tbl_ig_accounts (
	id SERIAL PRIMARY KEY,
	app_user_id INTEGER REFERENCES tbl_app_users(id) ON DELETE CASCADE,
	platform_ig_account_id VARCHAR(255) UNIQUE NOT NULL,
	platform_user_account_id VARCHAR(255),
	username VARCHAR(255) NOT NULL DEFAULT '',
	name VARCHAR(255) NOT NULL DEFAULT '',
	access_token TEXT NOT NULL,
	platform VARCHAR(50) NOT NULL DEFAULT 'instagram',
	token_expires_at TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tbl_products (
	id SERIAL PRIMARY KEY,
	ig_account_id INTEGER NOT NULL REFERENCES tbl_ig_accounts(id) ON DELETE CASCADE,
	name VARCHAR(255) NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	price DECIMAL(10, 2) NOT NULL DEFAULT 0,
	image_url TEXT NOT NULL DEFAULT '',
	product_link TEXT NOT NULL DEFAULT '',
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tbl_dm_templates (
	id SERIAL PRIMARY KEY,
	ig_account_id INTEGER NOT NULL REFERENCES tbl_ig_accounts(id) ON DELETE CASCADE,
	product_id INTEGER REFERENCES tbl_products(id) ON DELETE SET NULL,
	template_name VARCHAR(255) NOT NULL DEFAULT '',
	message_text TEXT NOT NULL,
	include_download_link BOOLEAN NOT NULL DEFAULT FALSE,
	download_link TEXT NOT NULL DEFAULT '',
	include_product_info BOOLEAN NOT NULL DEFAULT FALSE,
	is_default BOOLEAN NOT NULL DEFAULT FALSE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tracked_links (
	id SERIAL PRIMARY KEY,
	ig_account_id INTEGER NOT NULL REFERENCES tbl_ig_accounts(id) ON DELETE CASCADE,
	slug VARCHAR(32) UNIQUE NOT NULL,
	target_url TEXT NOT NULL,
	click_count BIGINT NOT NULL DEFAULT 0,
	last_clicked_at TIMESTAMPTZ,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS automation_rules (
	id SERIAL PRIMARY KEY,
	ig_account_id INTEGER NOT NULL REFERENCES tbl_ig_accounts(id) ON DELETE CASCADE,
	name VARCHAR(255) NOT NULL,
	post_id VARCHAR(255) NOT NULL DEFAULT '',
	match_mode VARCHAR(20) NOT NULL DEFAULT 'contains',
	keywords TEXT[] NOT NULL DEFAULT '{}',
	dm_message TEXT NOT NULL,
	public_reply_text TEXT NOT NULL DEFAULT '',
	link_url TEXT NOT NULL DEFAULT '',
	tracked_slug VARCHAR(32) NOT NULL DEFAULT '',
	delay_seconds INTEGER NOT NULL DEFAULT 0,
	cooldown_hours INTEGER NOT NULL DEFAULT 24,
	priority INTEGER NOT NULL DEFAULT 0,
	enabled BOOLEAN NOT NULL DEFAULT TRUE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_rules_account_enabled ON automation_rules(ig_account_id, enabled);

CREATE TABLE IF NOT EXISTS dm_jobs (
	id BIGSERIAL PRIMARY KEY,
	ig_account_id INTEGER REFERENCES tbl_ig_accounts(id) ON DELETE CASCADE,
	rule_id INTEGER REFERENCES automation_rules(id) ON DELETE SET NULL,
	platform_ig_id VARCHAR(255) NOT NULL,
	user_id VARCHAR(255) NOT NULL,
	username VARCHAR(255) NOT NULL DEFAULT '',
	post_id VARCHAR(255) NOT NULL,
	comment_id VARCHAR(255) NOT NULL,
	comment_text TEXT NOT NULL DEFAULT '',
	dm_message TEXT NOT NULL,
	public_reply_text TEXT NOT NULL DEFAULT '',
	status VARCHAR(24) NOT NULL DEFAULT 'pending',
	attempts INTEGER NOT NULL DEFAULT 0,
	max_attempts INTEGER NOT NULL DEFAULT 4,
	run_after TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	locked_at TIMESTAMPTZ,
	last_error TEXT NOT NULL DEFAULT '',
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Deduplicate exact webhook comment deliveries idempotently while allowing cooldown-based re-triggers.
CREATE UNIQUE INDEX IF NOT EXISTS idx_dm_jobs_comment_unique ON dm_jobs(comment_id) WHERE comment_id <> '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_dm_jobs_active_user_post ON dm_jobs(user_id, post_id) WHERE status IN ('pending', 'processing');
CREATE INDEX IF NOT EXISTS idx_dm_jobs_claimable ON dm_jobs(status, run_after) WHERE status = 'pending';

CREATE TABLE IF NOT EXISTS dm_logs (
	id SERIAL PRIMARY KEY,
	job_id BIGINT REFERENCES dm_jobs(id) ON DELETE SET NULL,
	ig_account_id INTEGER REFERENCES tbl_ig_accounts(id) ON DELETE CASCADE,
	rule_id INTEGER REFERENCES automation_rules(id) ON DELETE SET NULL,
	user_id VARCHAR(255) NOT NULL,
	username VARCHAR(255) NOT NULL DEFAULT '',
	post_id VARCHAR(255) NOT NULL,
	comment_id VARCHAR(255) NOT NULL,
	delivery_mode VARCHAR(32) NOT NULL DEFAULT 'private_reply',
	sent_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	status VARCHAR(50) NOT NULL,
	retry_count INTEGER NOT NULL DEFAULT 0,
	error_message TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_dm_logs_job_id ON dm_logs(job_id);
CREATE INDEX IF NOT EXISTS idx_dm_logs_cooldown ON dm_logs(user_id, post_id, status, sent_at DESC);
CREATE INDEX IF NOT EXISTS idx_dm_logs_status ON dm_logs(status);
CREATE INDEX IF NOT EXISTS idx_dm_logs_sent_at ON dm_logs(sent_at DESC);
