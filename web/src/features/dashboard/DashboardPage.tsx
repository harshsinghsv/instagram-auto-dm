import { useState } from "react";
import {
  AlertTriangle,
  FlaskConical,
  Link2,
  Plus,
  RotateCcw,
  Send,
  Workflow,
} from "lucide-react";
import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import type { AnalyticsSummary, AutomationRule, HealthStatus, LogItem } from "@/lib/types";
import { formatCompact, formatDateHeader, formatPercent, formatRelativeTime, initials } from "@/lib/format";
import { DEMO_DAILY_SERIES } from "@/lib/demo";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { KpiCard } from "@/components/shared/KpiCard";
import { StatusBadge } from "@/components/shared/StatusBadge";
import type { NavRoute } from "@/components/layout/CommandPalette";

interface DashboardPageProps {
  userName: string;
  analytics: AnalyticsSummary;
  rules: AutomationRule[];
  logs: LogItem[];
  health: HealthStatus | null;
  demoMode: boolean;
  onNavigate: (route: NavRoute) => void;
  onNewRule: () => void;
  onRetryJob: (jobId: number) => void;
}

const RANGES = ["7D", "30D", "3M", "12M"] as const;
const RULE_BAR_COLORS = ["bg-violet-500", "bg-blue-500", "bg-emerald-500", "bg-amber-500"];

export function DashboardPage({
  userName,
  analytics,
  rules,
  logs,
  health,
  demoMode,
  onNavigate,
  onNewRule,
  onRetryJob,
}: DashboardPageProps) {
  const [range, setRange] = useState<(typeof RANGES)[number]>("30D");
  const firstName = userName.split(" ")[0] || "there";
  const activeRules = rules.filter((r) => r.enabled);
  const failedLogs = logs.filter((l) => l.status === "failed");

  // Use real top-post counts when signed into live backend, or time-series in sample preview
  const chartData = demoMode
    ? DEMO_DAILY_SERIES[range]
    : analytics.top_posts.map((p) => ({
        label: p.post_id.slice(-6),
        sent: p.dm_count,
        clicks: 0,
      }));

  return (
    <div className="space-y-6">
      {/* Greeting Header Row */}
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4">
        <div>
          <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-muted-foreground">
            {formatDateHeader()}
          </p>
          <h1 className="text-2xl font-semibold tracking-tight mt-1">
            Welcome back, {firstName}
          </h1>
        </div>

        <div className="flex items-center gap-2">
          <Button variant="outline" onClick={() => onNavigate("simulator")}>
            <FlaskConical className="size-4" />
            Test simulator
          </Button>
          <Button variant="primary" onClick={onNewRule}>
            <Plus className="size-4" />
            Create rule
          </Button>
        </div>
      </div>

      {/* 4-up KPI Strip */}
      <div className="space-y-3">
        <p className="font-mono text-[10px] font-semibold uppercase tracking-[0.12em] text-muted-foreground">
          Automation overview
        </p>
        <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
          <KpiCard
            label="DMs delivered"
            value={formatCompact(analytics.total_sent)}
            subtitle={`${analytics.last_24_hours} in the last 24h`}
            icon={Send}
            accent="blue"
            onClick={() => onNavigate("logs")}
          />
          <KpiCard
            label="Failed deliveries"
            value={String(analytics.total_failed)}
            subtitle={failedLogs.length > 0 ? "Ready for manual retry" : "Zero errors pending"}
            icon={AlertTriangle}
            accent="orange"
            onClick={() => onNavigate("logs")}
          />
          <KpiCard
            label="Active rules"
            value={String(activeRules.length)}
            subtitle={`${rules.length} total configured`}
            icon={Workflow}
            accent="violet"
            onClick={() => onNavigate("rules")}
          />
          <KpiCard
            label="Tracked link clicks"
            value={formatCompact(analytics.total_clicks)}
            subtitle={`${formatPercent(analytics.success_rate)} delivery rate`}
            icon={Link2}
            accent="emerald"
            onClick={() => onNavigate("rules")}
          />
        </div>
      </div>

      {/* 2fr / 1fr Analytics + Active Rules Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-5">
        <Card className="lg:col-span-2 p-5 flex flex-col">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div>
              <h2 className="text-base font-semibold tracking-tight">Delivery performance</h2>
              <p className="text-xs text-muted-foreground mt-0.5">
                {demoMode ? "Private Replies volume over time" : "Volume grouped by top posts"}
              </p>
            </div>
            {demoMode && (
              <div className="inline-flex items-center rounded-[8px] border border-border bg-muted/40 p-0.5 self-start">
                {RANGES.map((r) => (
                  <button
                    key={r}
                    type="button"
                    onClick={() => setRange(r)}
                    className={`px-2.5 py-1 font-mono text-[11px] font-medium rounded-[6px] transition-colors cursor-pointer ${
                      range === r
                        ? "bg-background text-foreground shadow-xs"
                        : "text-muted-foreground hover:text-foreground"
                    }`}
                  >
                    {r}
                  </button>
                ))}
              </div>
            )}
          </div>

          {/* Inline KPI row matching AdminDeck */}
          <div className="grid grid-cols-3 gap-4 mt-5 mb-4">
            <div>
              <p className="text-xs text-muted-foreground">Total sent</p>
              <div className="flex items-baseline gap-2 mt-0.5">
                <span className="text-xl sm:text-2xl font-semibold tracking-tight tabular-nums">
                  {formatCompact(analytics.total_sent)}
                </span>
                <span className="text-xs font-medium text-success tabular-nums">
                  {formatPercent(analytics.success_rate)}
                </span>
              </div>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">Last 24h</p>
              <p className="text-xl sm:text-2xl font-semibold tracking-tight tabular-nums mt-0.5">
                {formatCompact(analytics.last_24_hours)}
              </p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">Queue depth</p>
              <p className="text-xl sm:text-2xl font-semibold tracking-tight tabular-nums mt-0.5">
                {health ? health.queue_pending + health.queue_active : 0}
              </p>
            </div>
          </div>

          <div className="h-[220px] w-full mt-auto">
            {chartData.length === 0 ? (
              <div className="h-full flex items-center justify-center rounded-[10px] border border-dashed border-border text-xs text-muted-foreground">
                No delivery data yet. Trigger a rule or test the simulator.
              </div>
            ) : (
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={chartData} margin={{ top: 8, right: 4, left: -20, bottom: 0 }}>
                  <CartesianGrid
                    vertical={false}
                    stroke="var(--border)"
                    strokeDasharray="3 3"
                  />
                  <XAxis
                    dataKey="label"
                    axisLine={false}
                    tickLine={false}
                    tick={{ fill: "var(--muted-foreground)", fontSize: 11 }}
                  />
                  <YAxis
                    axisLine={false}
                    tickLine={false}
                    tick={{ fill: "var(--muted-foreground)", fontSize: 11 }}
                  />
                  <Tooltip
                    cursor={{ fill: "var(--muted)", opacity: 0.45 }}
                    contentStyle={{
                      backgroundColor: "var(--card)",
                      borderColor: "var(--border)",
                      borderRadius: "10px",
                      fontSize: "12px",
                      color: "var(--foreground)",
                    }}
                  />
                  <Bar
                    dataKey="sent"
                    name="DMs sent"
                    fill="var(--primary)"
                    radius={[5, 5, 0, 0]}
                    maxBarSize={28}
                  />
                </BarChart>
              </ResponsiveContainer>
            )}
          </div>
        </Card>

        {/* Active Rules / Queue Rail */}
        <Card className="p-5 flex flex-col">
          <div className="flex items-center justify-between gap-2">
            <div>
              <h2 className="text-base font-semibold tracking-tight">Active rules</h2>
              <p className="text-xs text-muted-foreground mt-0.5">
                {activeRules.length} live triggers listening
              </p>
            </div>
            <Button variant="outline" size="sm" onClick={() => onNavigate("rules")}>
              Manage
            </Button>
          </div>

          <div className="mt-5 space-y-3 flex-1">
            {rules.slice(0, 4).map((rule, i) => (
              <div
                key={rule.id}
                className="flex items-start gap-3 py-1 cursor-pointer group"
                onClick={() => onNavigate("rules")}
              >
                <span
                  className={`mt-0.5 w-1 self-stretch rounded-full shrink-0 ${
                    rule.enabled ? RULE_BAR_COLORS[i % RULE_BAR_COLORS.length] : "bg-muted-foreground/30"
                  }`}
                />
                <div className="min-w-0 flex-1">
                  <p className="text-sm font-medium text-foreground group-hover:underline truncate">
                    {rule.name}
                  </p>
                  <p className="text-xs text-muted-foreground truncate mt-0.5 font-mono">
                    {rule.match_mode} · {rule.keywords.slice(0, 3).join(", ") || "any comment"}
                  </p>
                </div>
                <span className="text-[10px] font-mono uppercase text-muted-foreground pt-0.5">
                  {rule.delay_seconds}s
                </span>
              </div>
            ))}
            {rules.length === 0 && (
              <p className="text-xs text-muted-foreground py-8 text-center">
                No rules configured yet.
              </p>
            )}
          </div>

          <div className="mt-5 pt-4 border-t border-border space-y-2">
            <p className="font-mono text-[10px] font-semibold uppercase tracking-[0.12em] text-muted-foreground">
              Engine status
            </p>
            <div className="flex items-center justify-between text-xs">
              <span className="text-muted-foreground">Graph API</span>
              <span className="font-mono text-foreground">{health?.graph_version ?? "v22.0"}</span>
            </div>
            <div className="flex items-center justify-between text-xs">
              <span className="text-muted-foreground">Token encryption</span>
              <StatusBadge
                label={health?.token_cipher ? "AES-256-GCM" : "Dev plain"}
                tone={health?.token_cipher ? "success" : "warning"}
              />
            </div>
            <div className="flex items-center justify-between text-xs">
              <span className="text-muted-foreground">Webhook HMAC</span>
              <StatusBadge
                label={health?.hmac_enforced ? "Enforced" : "Dev open"}
                tone={health?.hmac_enforced ? "success" : "warning"}
              />
            </div>
          </div>
        </Card>
      </div>

      {/* Recent Deliveries Table Card */}
      <Card className="overflow-hidden">
        <div className="flex items-center justify-between px-5 py-4 border-b border-border">
          <div>
            <h2 className="text-base font-semibold tracking-tight">Recent deliveries</h2>
            <p className="text-xs text-muted-foreground mt-0.5">
              Latest Private Reply dispatches from the Postgres queue
            </p>
          </div>
          <Button variant="outline" size="sm" onClick={() => onNavigate("logs")}>
            View all
          </Button>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full border-collapse text-sm">
            <thead>
              <tr className="border-b border-border bg-muted/30">
                <th className="px-5 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Job
                </th>
                <th className="px-5 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Recipient
                </th>
                <th className="px-5 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Mode
                </th>
                <th className="px-5 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Status
                </th>
                <th className="px-5 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Time
                </th>
                <th className="px-5 py-2.5 text-right font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Action
                </th>
              </tr>
            </thead>
            <tbody>
              {logs.slice(0, 6).map((log) => (
                <tr
                  key={log.id}
                  className="border-t border-border hover:bg-muted/30 transition-colors"
                >
                  <td className="px-5 py-3 font-mono text-[13px] text-foreground/75 whitespace-nowrap">
                    #{log.job_id ?? log.id}
                  </td>
                  <td className="px-5 py-3">
                    <div className="flex items-center gap-2.5">
                      <div className="flex size-[30px] shrink-0 items-center justify-center rounded-full bg-muted text-[11px] font-semibold">
                        {initials(log.username || log.user_id)}
                      </div>
                      <div className="min-w-0">
                        <p className="text-[13px] font-semibold leading-tight truncate">
                          @{log.username || "unknown"}
                        </p>
                        <p className="text-[11px] font-mono text-muted-foreground leading-tight truncate">
                          post {log.post_id.slice(-8)}
                        </p>
                      </div>
                    </div>
                  </td>
                  <td className="px-5 py-3 font-mono text-xs text-muted-foreground whitespace-nowrap">
                    {log.delivery_mode}
                  </td>
                  <td className="px-5 py-3 whitespace-nowrap">
                    <StatusBadge
                      label={log.status === "sent" ? "Sent" : log.status === "failed" ? "Failed" : "Pending"}
                      tone={log.status === "sent" ? "success" : log.status === "failed" ? "danger" : "warning"}
                    />
                  </td>
                  <td className="px-5 py-3 text-[13px] text-muted-foreground whitespace-nowrap tabular-nums">
                    {formatRelativeTime(log.sent_at)}
                  </td>
                  <td className="px-5 py-3 text-right whitespace-nowrap">
                    {log.status === "failed" && log.job_id ? (
                      <Button variant="outline" size="sm" onClick={() => onRetryJob(log.job_id!)}>
                        <RotateCcw className="size-3" />
                        Retry
                      </Button>
                    ) : (
                      <span className="font-mono text-xs text-muted-foreground">—</span>
                    )}
                  </td>
                </tr>
              ))}
              {logs.length === 0 && (
                <tr>
                  <td colSpan={6} className="px-5 py-10 text-center text-xs text-muted-foreground">
                    No DM deliveries recorded yet.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </Card>
    </div>
  );
}
