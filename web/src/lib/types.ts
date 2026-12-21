export type MatchMode = "contains" | "exact" | "regex" | "any";

export interface AuthSession {
  token: string;
  user_id: number;
  email: string;
  name: string;
  demo?: boolean;
}

export interface IGAccount {
  id: number;
  ig_business_id: string;
  username: string;
  name: string;
  platform: string;
  token_expires_at?: string;
  updated_at: string;
}

export interface Product {
  id: number;
  ig_account_id: number;
  name: string;
  description: string;
  price: number;
  image_url: string;
  product_link: string;
}

export interface ProductInput {
  name: string;
  description: string;
  price: number;
  image_url: string;
  product_link: string;
}

export interface DMTemplate {
  id: number;
  ig_account_id: number;
  product_id?: number;
  template_name: string;
  message_text: string;
  include_download_link: boolean;
  download_link: string;
  include_product_info: boolean;
  is_default: boolean;
}

export interface DMTemplateInput {
  product_id?: number;
  template_name: string;
  message_text: string;
  include_download_link: boolean;
  download_link: string;
  include_product_info: boolean;
  is_default: boolean;
}

export interface AutomationRule {
  id: number;
  ig_account_id: number;
  name: string;
  post_id?: string;
  match_mode: MatchMode;
  keywords: string[];
  dm_message: string;
  public_reply_text?: string;
  link_url?: string;
  tracked_slug?: string;
  delay_seconds: number;
  cooldown_hours: number;
  priority: number;
  enabled: boolean;
}

export interface RuleInput {
  name: string;
  post_id: string;
  match_mode: MatchMode;
  keywords: string[];
  dm_message: string;
  public_reply_text: string;
  link_url: string;
  delay_seconds: number;
  cooldown_hours: number;
  priority: number;
  enabled: boolean;
}

export interface SimulateResult {
  matched: boolean;
  rule?: AutomationRule;
  rendered_dm?: string;
  rendered_public_reply?: string;
  resolved_link?: string;
}

export interface LogItem {
  id: number;
  job_id?: number;
  post_id: string;
  comment_id: string;
  user_id: string;
  username: string;
  delivery_mode: string;
  status: "sent" | "failed" | "pending";
  retry_count: number;
  error_message: string;
  sent_at: string;
}

export interface PostStat {
  post_id: string;
  dm_count: number;
}

export interface AnalyticsSummary {
  total_sent: number;
  total_failed: number;
  success_rate: number;
  last_24_hours: number;
  total_clicks: number;
  top_posts: PostStat[];
}

export interface HealthStatus {
  status: string;
  graph_version: string;
  token_cipher: boolean;
  hmac_enforced: boolean;
  oauth_configured?: boolean;
  queue_pending: number;
  queue_active: number;
  queue_failed: number;
}
