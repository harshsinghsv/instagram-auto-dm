import { useState, type FormEvent } from "react";
import { Check, Copy, ExternalLink, Lock, ShieldCheck, Trash2 } from "lucide-react";
import type { HealthStatus, IGAccount } from "@/lib/types";
import { formatRelativeTime } from "@/lib/format";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Input } from "@/components/ui/Input";
import { StatusBadge } from "@/components/shared/StatusBadge";

interface AccountsPageProps {
  accounts: IGAccount[];
  health: HealthStatus | null;
  oauthNotice?: { status: "success" | "error"; message: string } | null;
  onDismissNotice?: () => void;
  onConnectAccount: (body: {
    ig_business_id: string;
    access_token: string;
    ig_username: string;
    ig_business_name: string;
  }) => Promise<void>;
  onDeleteAccount: (accountId: number) => Promise<void>;
  onStartOAuth: () => Promise<void>;
}

function getTokenExpiryBadge(iso?: string): { label: string; tone: "success" | "warning" | "danger" | "neutral" } | null {
  if (!iso) return null;
  const ms = new Date(iso).getTime() - Date.now();
  const days = Math.ceil(ms / 86_400_000);
  if (days <= 0) return { label: "Token expired", tone: "danger" };
  if (days <= 7) return { label: `Expires in ${days}d`, tone: "warning" };
  return { label: `Expires in ${days}d`, tone: "success" };
}

export function AccountsPage({
  accounts,
  health,
  oauthNotice,
  onDismissNotice,
  onConnectAccount,
  onDeleteAccount,
  onStartOAuth,
}: AccountsPageProps) {
  const [igID, setIgID] = useState("");
  const [username, setUsername] = useState("");
  const [businessName, setBusinessName] = useState("");
  const [accessToken, setAccessToken] = useState("");
  const [saving, setSaving] = useState(false);
  const [startingOAuth, setStartingOAuth] = useState(false);
  const [error, setError] = useState("");
  const [savedMsg, setSavedMsg] = useState("");
  const [copiedWebhook, setCopiedWebhook] = useState(false);

  const webhookUrl = `${window.location.origin}/webhook`;

  const handleOAuthClick = async () => {
    setError("");
    setStartingOAuth(true);
    try {
      await onStartOAuth();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to start Instagram OAuth");
    } finally {
      setStartingOAuth(false);
    }
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setSavedMsg("");
    setSaving(true);
    try {
      await onConnectAccount({
        ig_business_id: igID.trim(),
        ig_username: username.trim().replace(/^@/, ""),
        ig_business_name: businessName.trim(),
        access_token: accessToken.trim(),
      });
      setIgID("");
      setUsername("");
      setBusinessName("");
      setAccessToken("");
      setSavedMsg("Instagram account linked and token encrypted.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to connect account");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-muted-foreground">
          Operations
        </p>
        <h1 className="text-2xl font-semibold tracking-tight mt-1">Accounts &amp; security</h1>
        <p className="text-sm text-muted-foreground mt-0.5">
          Link Instagram Business accounts, inspect runtime security posture, and copy your webhook URL.
        </p>
      </div>

      {oauthNotice && (
        <div
          className={
            oauthNotice.status === "success"
              ? "rounded-[10px] border border-success/30 bg-success/10 px-4 py-2.5 text-xs text-success flex items-center justify-between gap-2"
              : "rounded-[10px] border border-danger/30 bg-danger/10 px-4 py-2.5 text-xs text-danger flex items-center justify-between gap-2"
          }
        >
          <span>{oauthNotice.message}</span>
          {onDismissNotice && (
            <button
              type="button"
              onClick={onDismissNotice}
              className="underline cursor-pointer shrink-0"
            >
              Dismiss
            </button>
          )}
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-5 gap-5">
        <Card className="lg:col-span-3 p-5 space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex items-center gap-2">
              <Lock className="size-4 text-muted-foreground" />
              <h2 className="text-base font-semibold tracking-tight">Connect Instagram account</h2>
            </div>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={startingOAuth || health?.oauth_configured === false}
              onClick={() => void handleOAuthClick()}
            >
              <ExternalLink className="size-3.5" />
              {startingOAuth ? "Redirecting…" : "Connect with Instagram"}
            </Button>
          </div>
          {health?.oauth_configured === false && (
            <p className="rounded-[8px] border border-border bg-muted/40 px-3 py-2 text-[11px] text-muted-foreground">
              Set <code className="font-mono">META_APP_ID</code>, <code className="font-mono">META_APP_SECRET</code>, and <code className="font-mono">META_REDIRECT_URI</code> to enable one-click Meta OAuth, or link manually below.
            </p>
          )}

          <form onSubmit={handleSubmit} className="space-y-3.5">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">IG Business ID</label>
                <Input
                  required
                  placeholder="17841458291042"
                  value={igID}
                  onChange={(e) => setIgID(e.target.value)}
                />
              </div>
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">Username</label>
                <Input
                  placeholder="harshsinghsv"
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                />
              </div>
            </div>

            <div className="space-y-1">
              <label className="text-xs font-medium text-muted-foreground">Display name</label>
              <Input
                placeholder="Harsh Singh"
                value={businessName}
                onChange={(e) => setBusinessName(e.target.value)}
              />
            </div>

            <div className="space-y-1">
              <label className="text-xs font-medium text-muted-foreground">
                Long-lived access token
              </label>
              <Input
                required
                type="password"
                placeholder="IGQVJ..."
                value={accessToken}
                onChange={(e) => setAccessToken(e.target.value)}
              />
              <p className="text-[11px] text-muted-foreground">
                Encrypted at rest with AES-256-GCM when <code className="font-mono">TOKEN_ENC_KEY</code> is configured.
              </p>
            </div>

            {error && (
              <p className="rounded-[8px] border border-danger/30 bg-danger/10 px-3 py-2 text-xs text-danger">
                {error}
              </p>
            )}
            {savedMsg && (
              <p className="rounded-[8px] border border-success/30 bg-success/10 px-3 py-2 text-xs text-success">
                {savedMsg}
              </p>
            )}

            <Button type="submit" variant="primary" disabled={saving}>
              {saving ? "Linking…" : "Save account"}
            </Button>
          </form>
        </Card>

        <div className="lg:col-span-2 space-y-5">
          <Card className="p-5 space-y-3">
            <div className="flex items-center gap-2">
              <ShieldCheck className="size-4 text-muted-foreground" />
              <h2 className="text-base font-semibold tracking-tight">Security posture</h2>
            </div>

            <div className="space-y-2.5 text-xs pt-1">
              <div className="flex items-center justify-between">
                <span className="text-muted-foreground">API status</span>
                <StatusBadge
                  label={health?.status === "healthy" ? "Healthy" : "Offline"}
                  tone={health?.status === "healthy" ? "success" : "neutral"}
                />
              </div>
              <div className="flex items-center justify-between">
                <span className="text-muted-foreground">Graph API version</span>
                <span className="font-mono">{health?.graph_version ?? "v22.0"}</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-muted-foreground">AES-256-GCM tokens</span>
                <StatusBadge
                  label={health?.token_cipher ? "Enabled" : "Dev plain"}
                  tone={health?.token_cipher ? "success" : "warning"}
                />
              </div>
              <div className="flex items-center justify-between">
                <span className="text-muted-foreground">Webhook HMAC-SHA256</span>
                <StatusBadge
                  label={health?.hmac_enforced ? "Enforced" : "Dev open"}
                  tone={health?.hmac_enforced ? "success" : "warning"}
                />
              </div>
              <div className="flex items-center justify-between">
                <span className="text-muted-foreground">Meta OAuth flow</span>
                <StatusBadge
                  label={health?.oauth_configured ? "Ready" : "Manual only"}
                  tone={health?.oauth_configured ? "success" : "neutral"}
                />
              </div>
            </div>

            <div className="pt-3 border-t border-border space-y-1.5">
              <p className="font-mono text-[10px] uppercase tracking-[0.1em] text-muted-foreground">
                Meta webhook callback URL
              </p>
              <div className="flex items-center gap-2">
                <Input readOnly value={webhookUrl} className="h-8 font-mono text-xs" />
                <Button
                  variant="outline"
                  size="icon"
                  onClick={() => {
                    void navigator.clipboard.writeText(webhookUrl);
                    setCopiedWebhook(true);
                    setTimeout(() => setCopiedWebhook(false), 1500);
                  }}
                  aria-label="Copy webhook URL"
                >
                  {copiedWebhook ? <Check className="size-3.5 text-success" /> : <Copy className="size-3.5" />}
                </Button>
              </div>
            </div>
          </Card>

          <Card className="p-5 space-y-3">
            <h2 className="text-base font-semibold tracking-tight">Linked accounts</h2>
            <div className="space-y-2">
              {accounts.map((acct) => {
                const exp = getTokenExpiryBadge(acct.token_expires_at);
                return (
                  <div
                    key={acct.id}
                    className="rounded-[10px] border border-border bg-muted/30 px-3 py-2.5 flex items-center justify-between gap-2"
                  >
                    <div className="min-w-0">
                      <div className="flex items-center gap-2">
                        <p className="text-sm font-semibold truncate">
                          @{acct.username || acct.ig_business_id}
                        </p>
                        {exp && <StatusBadge label={exp.label} tone={exp.tone} />}
                      </div>
                      <p className="text-[11px] font-mono text-muted-foreground truncate">
                        ID {acct.ig_business_id} · {formatRelativeTime(acct.updated_at)}
                      </p>
                    </div>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => void onDeleteAccount(acct.id)}
                      title="Disconnect account"
                      aria-label="Disconnect account"
                    >
                      <Trash2 className="size-3.5 text-danger" />
                    </Button>
                  </div>
                );
              })}
              {accounts.length === 0 && (
                <p className="text-xs text-muted-foreground">No accounts linked yet.</p>
              )}
            </div>
          </Card>
        </div>
      </div>
    </div>
  );
}
