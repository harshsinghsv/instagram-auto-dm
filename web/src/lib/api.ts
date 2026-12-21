import type {
  AnalyticsSummary,
  AuthSession,
  AutomationRule,
  DMTemplate,
  DMTemplateInput,
  HealthStatus,
  IGAccount,
  LogItem,
  Product,
  ProductInput,
  RuleInput,
  SimulateResult,
} from "./types";

const TOKEN_KEY = "replyflow_session_v1";

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

export function loadStoredSession(): AuthSession | null {
  try {
    const raw = window.localStorage.getItem(TOKEN_KEY);
    if (!raw) return null;
    return JSON.parse(raw) as AuthSession;
  } catch {
    return null;
  }
}

export function saveStoredSession(session: AuthSession | null) {
  try {
    if (!session) window.localStorage.removeItem(TOKEN_KEY);
    else window.localStorage.setItem(TOKEN_KEY, JSON.stringify(session));
  } catch {
    // ignore storage errors
  }
}

let unauthorizedHandler: (() => void) | null = null;
export function setUnauthorizedHandler(fn: (() => void) | null) {
  unauthorizedHandler = fn;
}

async function request<T>(
  path: string,
  options: RequestInit & { token?: string } = {},
): Promise<T> {
  const { token, headers, ...rest } = options;
  const res = await fetch(path, {
    ...rest,
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(headers ?? {}),
    },
  });

  if (res.status === 401 && token && unauthorizedHandler) {
    unauthorizedHandler();
  }

  const text = await res.text();
  const data = text ? JSON.parse(text) : {};

  if (!res.ok) {
    throw new ApiError(res.status, data?.error || `Request failed (${res.status})`);
  }
  return data as T;
}

export const api = {
  health: () => request<HealthStatus>("/health"),

  signup: (email: string, password: string, name: string) =>
    request<AuthSession>("/api/auth/signup", {
      method: "POST",
      body: JSON.stringify({ email, password, name }),
    }),

  login: (email: string, password: string) =>
    request<AuthSession>("/api/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),

  me: (token: string) =>
    request<{ user_id: number; email: string; name: string }>("/api/auth/me", { token }),

  listAccounts: (token: string) =>
    request<{ accounts: IGAccount[] }>("/api/accounts", { token }),

  connectAccount: (
    token: string,
    body: { ig_business_id: string; access_token: string; ig_username: string; ig_business_name: string },
  ) =>
    request<{ account_id: number; ig_business_id: string; encrypted: boolean }>("/api/accounts", {
      method: "POST",
      token,
      body: JSON.stringify(body),
    }),

  deleteAccount: (token: string, accountId: number) =>
    request<{ deleted: boolean }>(`/api/accounts/${accountId}`, {
      method: "DELETE",
      token,
    }),

  startMetaOAuth: (token: string) =>
    request<{ auth_url: string }>("/api/oauth/meta/start", { token }),

  listProducts: (token: string, accountId: number) =>
    request<{ products: Product[] }>(`/api/accounts/${accountId}/products`, { token }),

  createProduct: (token: string, accountId: number, input: ProductInput) =>
    request<{ product_id: number }>(`/api/accounts/${accountId}/products`, {
      method: "POST",
      token,
      body: JSON.stringify(input),
    }),

  updateProduct: (token: string, accountId: number, productId: number, input: ProductInput) =>
    request<{ updated: boolean }>(`/api/accounts/${accountId}/products/${productId}`, {
      method: "PATCH",
      token,
      body: JSON.stringify(input),
    }),

  deleteProduct: (token: string, accountId: number, productId: number) =>
    request<{ deleted: boolean }>(`/api/accounts/${accountId}/products/${productId}`, {
      method: "DELETE",
      token,
    }),

  listTemplates: (token: string, accountId: number) =>
    request<{ templates: DMTemplate[] }>(`/api/accounts/${accountId}/dm-templates`, { token }),

  createTemplate: (token: string, accountId: number, input: DMTemplateInput) =>
    request<{ template_id: number }>(`/api/accounts/${accountId}/dm-templates`, {
      method: "POST",
      token,
      body: JSON.stringify(input),
    }),

  updateTemplate: (token: string, accountId: number, templateId: number, input: DMTemplateInput) =>
    request<{ updated: boolean }>(`/api/accounts/${accountId}/dm-templates/${templateId}`, {
      method: "PATCH",
      token,
      body: JSON.stringify(input),
    }),

  deleteTemplate: (token: string, accountId: number, templateId: number) =>
    request<{ deleted: boolean }>(`/api/accounts/${accountId}/dm-templates/${templateId}`, {
      method: "DELETE",
      token,
    }),

  listRules: (token: string, accountId: number) =>
    request<{ rules: AutomationRule[] }>(`/api/accounts/${accountId}/rules`, { token }),

  createRule: (token: string, accountId: number, input: RuleInput) =>
    request<{ rule_id: number; tracked_slug?: string; tracked_url?: string }>(
      `/api/accounts/${accountId}/rules`,
      { method: "POST", token, body: JSON.stringify(input) },
    ),

  updateRule: (token: string, accountId: number, ruleId: number, input: RuleInput) =>
    request<{ updated: boolean }>(`/api/accounts/${accountId}/rules/${ruleId}`, {
      method: "PATCH",
      token,
      body: JSON.stringify(input),
    }),

  deleteRule: (token: string, accountId: number, ruleId: number) =>
    request<{ deleted: boolean }>(`/api/accounts/${accountId}/rules/${ruleId}`, {
      method: "DELETE",
      token,
    }),

  simulateRule: (
    token: string,
    accountId: number,
    input: { post_id: string; username: string; comment_text: string },
  ) =>
    request<SimulateResult>(`/api/accounts/${accountId}/rules/simulate`, {
      method: "POST",
      token,
      body: JSON.stringify(input),
    }),

  analytics: (token: string) => request<AnalyticsSummary>("/api/analytics", { token }),

  logs: (token: string, limit = 60) =>
    request<{ logs: LogItem[] }>(`/api/logs?limit=${limit}`, { token }),

  retryJob: (token: string, jobId: number) =>
    request<{ requeued: boolean; job_id: number }>(`/api/jobs/${jobId}/retry`, {
      method: "POST",
      token,
    }),
};
