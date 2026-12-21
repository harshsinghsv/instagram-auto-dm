import { useState } from "react";
import { RotateCcw, Search } from "lucide-react";
import type { LogItem } from "@/lib/types";
import { formatRelativeTime, initials } from "@/lib/format";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Input } from "@/components/ui/Input";
import { StatusBadge } from "@/components/shared/StatusBadge";

interface LogsPageProps {
  logs: LogItem[];
  onRetryJob: (jobId: number) => void;
}

const FILTERS = ["all", "sent", "failed"] as const;

export function LogsPage({ logs, onRetryJob }: LogsPageProps) {
  const [filter, setFilter] = useState<(typeof FILTERS)[number]>("all");
  const [search, setSearch] = useState("");

  const q = search.trim().toLowerCase();
  const filtered = logs.filter((l) => {
    if (filter !== "all" && l.status !== filter) return false;
    if (!q) return true;
    return (
      l.username.toLowerCase().includes(q) ||
      l.post_id.toLowerCase().includes(q) ||
      l.error_message.toLowerCase().includes(q)
    );
  });

  return (
    <div className="space-y-6">
      <div>
        <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-muted-foreground">
          Operations
        </p>
        <h1 className="text-2xl font-semibold tracking-tight mt-1">Delivery logs</h1>
        <p className="text-sm text-muted-foreground mt-0.5">
          Inspect every Private Reply attempt, Meta error code, and retry failed jobs in one click.
        </p>
      </div>

      <Card className="overflow-hidden">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 px-5 py-3.5 border-b border-border">
          <div className="inline-flex items-center rounded-[8px] border border-border bg-muted/40 p-0.5 self-start">
            {FILTERS.map((f) => (
              <button
                key={f}
                type="button"
                onClick={() => setFilter(f)}
                className={`px-3 py-1 rounded-[6px] text-xs font-medium capitalize transition-colors cursor-pointer ${
                  filter === f
                    ? "bg-background text-foreground shadow-xs"
                    : "text-muted-foreground hover:text-foreground"
                }`}
              >
                {f}
              </button>
            ))}
          </div>

          <div className="relative w-full sm:w-[260px]">
            <Search className="size-3.5 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2" />
            <Input
              className="h-8 pl-8 text-xs"
              placeholder="Filter handle, post ID, error…"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </div>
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
                  Status
                </th>
                <th className="px-5 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Attempts
                </th>
                <th className="px-5 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Detail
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
              {filtered.map((log) => (
                <tr key={log.id} className="border-t border-border hover:bg-muted/30 transition-colors">
                  <td className="px-5 py-3 font-mono text-[13px] text-foreground/75 whitespace-nowrap">
                    #{log.job_id ?? log.id}
                  </td>
                  <td className="px-5 py-3 whitespace-nowrap">
                    <div className="flex items-center gap-2.5">
                      <div className="flex size-7 items-center justify-center rounded-full bg-muted text-[10px] font-semibold">
                        {initials(log.username || log.user_id)}
                      </div>
                      <span className="text-[13px] font-medium">@{log.username || "unknown"}</span>
                    </div>
                  </td>
                  <td className="px-5 py-3 whitespace-nowrap">
                    <StatusBadge
                      label={log.status === "sent" ? "Sent" : log.status === "failed" ? "Failed" : "Pending"}
                      tone={log.status === "sent" ? "success" : log.status === "failed" ? "danger" : "warning"}
                    />
                  </td>
                  <td className="px-5 py-3 font-mono text-xs text-muted-foreground tabular-nums">
                    {log.retry_count}
                  </td>
                  <td className="px-5 py-3 text-xs text-muted-foreground max-w-[300px] truncate font-mono">
                    {log.error_message || log.delivery_mode}
                  </td>
                  <td className="px-5 py-3 text-xs text-muted-foreground whitespace-nowrap tabular-nums">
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
              {filtered.length === 0 && (
                <tr>
                  <td colSpan={7} className="px-5 py-12 text-center text-xs text-muted-foreground">
                    No logs match your current filter.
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
