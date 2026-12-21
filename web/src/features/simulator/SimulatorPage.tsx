import { useState, type FormEvent } from "react";
import { Play } from "lucide-react";
import type { AutomationRule, SimulateResult } from "@/lib/types";
import { renderPreviewTemplate } from "@/lib/format";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Input, Textarea } from "@/components/ui/Input";
import { StatusBadge } from "@/components/shared/StatusBadge";
import { DmPreview } from "@/components/shared/DmPreview";

interface SimulatorPageProps {
  accountUsername: string;
  rules: AutomationRule[];
  demoMode: boolean;
  onSimulate: (input: {
    post_id: string;
    username: string;
    comment_text: string;
  }) => Promise<SimulateResult>;
}

function localMatch(
  rules: AutomationRule[],
  postId: string,
  username: string,
  commentText: string,
): SimulateResult {
  const cleaned = commentText.trim().toLowerCase();
  const sorted = [...rules]
    .filter((r) => r.enabled && (!r.post_id || r.post_id === postId))
    .sort((a, b) => b.priority - a.priority || Number(Boolean(b.post_id)) - Number(Boolean(a.post_id)));

  for (const r of sorted) {
    let hit = false;
    if (r.match_mode === "any") hit = cleaned.length > 0;
    else if (r.match_mode === "exact") hit = r.keywords.some((k) => k.trim().toLowerCase() === cleaned);
    else if (r.match_mode === "regex") {
      hit = r.keywords.some((pat) => {
        try {
          return new RegExp(pat, "i").test(commentText);
        } catch {
          return false;
        }
      });
    } else {
      hit = r.keywords.some((k) => k.trim() && cleaned.includes(k.trim().toLowerCase()));
    }

    if (hit) {
      const link = r.tracked_slug
        ? `${window.location.origin}/r/${r.tracked_slug}`
        : r.link_url || "";
      return {
        matched: true,
        rule: r,
        resolved_link: link,
        rendered_dm: renderPreviewTemplate(r.dm_message, username, commentText, link),
        rendered_public_reply: r.public_reply_text
          ? renderPreviewTemplate(r.public_reply_text, username, commentText, link)
          : "",
      };
    }
  }
  return { matched: false };
}

export function SimulatorPage({
  accountUsername,
  rules,
  demoMode,
  onSimulate,
}: SimulatorPageProps) {
  const [postId, setPostId] = useState("1804920182931");
  const [username, setUsername] = useState("ananya.dev");
  const [commentText, setCommentText] = useState("Can you send the swift download link?");
  const [result, setResult] = useState<SimulateResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const handleRun = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const res = demoMode
        ? localMatch(rules, postId.trim(), username.trim(), commentText)
        : await onSimulate({
            post_id: postId.trim(),
            username: username.trim(),
            comment_text: commentText,
          });
      setResult(res);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Simulation failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-muted-foreground">
          Dry-run workbench
        </p>
        <h1 className="text-2xl font-semibold tracking-tight mt-1">Webhook simulator</h1>
        <p className="text-sm text-muted-foreground mt-0.5">
          Test mock Instagram comments against your live rule engine with zero Meta API calls.
        </p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
        <Card className="p-5">
          <form onSubmit={handleRun} className="space-y-4">
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">Post / Reel ID</label>
                <Input
                  value={postId}
                  onChange={(e) => setPostId(e.target.value)}
                  placeholder="Optional post ID"
                />
              </div>
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">Commenter handle</label>
                <Input
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                  placeholder="alex"
                />
              </div>
            </div>

            <div className="space-y-1">
              <label className="text-xs font-medium text-muted-foreground">Comment text</label>
              <Textarea
                required
                value={commentText}
                onChange={(e) => setCommentText(e.target.value)}
                placeholder="Type a comment like 'send me the guide'"
              />
            </div>

            {error && (
              <p className="rounded-[8px] border border-danger/30 bg-danger/10 px-3 py-2 text-xs text-danger">
                {error}
              </p>
            )}

            <Button type="submit" variant="primary" disabled={loading}>
              <Play className="size-3.5" />
              {loading ? "Evaluating…" : "Run dry simulation"}
            </Button>
          </form>
        </Card>

        <Card className="p-5 space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-base font-semibold tracking-tight">Evaluation result</h2>
            {result && (
              <StatusBadge
                label={result.matched ? "Matched" : "No match"}
                tone={result.matched ? "success" : "neutral"}
              />
            )}
          </div>

          {!result && (
            <p className="text-xs text-muted-foreground py-10 text-center rounded-[10px] border border-dashed border-border">
              Submit a mock comment on the left to inspect which rule wins and preview the rendered DM.
            </p>
          )}

          {result && !result.matched && (
            <div className="rounded-[10px] border border-border bg-muted/30 p-4 text-sm text-muted-foreground">
              No enabled rule matched this comment and post scope.
            </div>
          )}

          {result && result.matched && result.rule && (
            <div className="space-y-4">
              <div className="grid grid-cols-2 gap-3 text-xs">
                <div className="rounded-[10px] border border-border bg-muted/30 p-3">
                  <p className="font-mono text-[10px] uppercase text-muted-foreground">Winning rule</p>
                  <p className="font-semibold text-foreground mt-0.5">{result.rule.name}</p>
                </div>
                <div className="rounded-[10px] border border-border bg-muted/30 p-3">
                  <p className="font-mono text-[10px] uppercase text-muted-foreground">Dispatch</p>
                  <p className="font-mono text-foreground mt-0.5">
                    {result.rule.delay_seconds}s delay · {result.rule.cooldown_hours}h cooldown
                  </p>
                </div>
              </div>

              <DmPreview
                accountUsername={accountUsername}
                commenterUsername={username}
                commentText={commentText}
                dmText={result.rendered_dm || ""}
                publicReplyText={result.rendered_public_reply}
              />
            </div>
          )}
        </Card>
      </div>
    </div>
  );
}
