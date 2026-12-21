import { useState, type FormEvent } from "react";
import { Copy, Check, Pencil, Plus, Trash2 } from "lucide-react";
import type { AutomationRule, MatchMode, RuleInput } from "@/lib/types";
import { renderPreviewTemplate } from "@/lib/format";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Input, Select, Textarea } from "@/components/ui/Input";
import { Modal } from "@/components/ui/Modal";
import { StatusBadge } from "@/components/shared/StatusBadge";
import { DmPreview } from "@/components/shared/DmPreview";

interface RulesPageProps {
  rules: AutomationRule[];
  accountUsername: string;
  createModalOpen: boolean;
  onOpenCreate: () => void;
  onCloseCreate: () => void;
  onSaveRule: (input: RuleInput, editingId?: number) => Promise<void>;
  onDeleteRule: (ruleId: number) => Promise<void>;
  onToggleRule: (rule: AutomationRule) => Promise<void>;
}

const EMPTY_FORM: RuleInput = {
  name: "",
  post_id: "",
  match_mode: "contains",
  keywords: [],
  dm_message: "Hey @{{username}}! Here is what you asked for: {{link}}",
  public_reply_text: "Sent it to your DMs!",
  link_url: "",
  delay_seconds: 5,
  cooldown_hours: 24,
  priority: 1,
  enabled: true,
};

export function RulesPage({
  rules,
  accountUsername,
  createModalOpen,
  onOpenCreate,
  onCloseCreate,
  onSaveRule,
  onDeleteRule,
  onToggleRule,
}: RulesPageProps) {
  const [editing, setEditing] = useState<AutomationRule | null>(null);
  const [form, setForm] = useState<RuleInput>(EMPTY_FORM);
  const [keywordsRaw, setKeywordsRaw] = useState("link, guide");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const [copiedSlug, setCopiedSlug] = useState<string | null>(null);

  const openModalForEdit = (rule: AutomationRule) => {
    setEditing(rule);
    setForm({
      name: rule.name,
      post_id: rule.post_id ?? "",
      match_mode: rule.match_mode,
      keywords: rule.keywords,
      dm_message: rule.dm_message,
      public_reply_text: rule.public_reply_text ?? "",
      link_url: rule.link_url ?? "",
      delay_seconds: rule.delay_seconds,
      cooldown_hours: rule.cooldown_hours,
      priority: rule.priority,
      enabled: rule.enabled,
    });
    setKeywordsRaw(rule.keywords.join(", "));
    setError("");
    onOpenCreate();
  };

  const openModalNew = () => {
    setEditing(null);
    setForm(EMPTY_FORM);
    setKeywordsRaw("link, guide");
    setError("");
    onOpenCreate();
  };

  const handleClose = () => {
    setEditing(null);
    setError("");
    onCloseCreate();
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setSaving(true);
    try {
      const keywords = keywordsRaw
        .split(",")
        .map((k) => k.trim())
        .filter(Boolean);
      await onSaveRule({ ...form, keywords }, editing?.id);
      handleClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save rule");
    } finally {
      setSaving(false);
    }
  };

  const copyTracked = (slug: string) => {
    const url = `${window.location.origin}/r/${slug}`;
    void navigator.clipboard.writeText(url);
    setCopiedSlug(slug);
    setTimeout(() => setCopiedSlug(null), 1500);
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4">
        <div>
          <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-muted-foreground">
            Automations
          </p>
          <h1 className="text-2xl font-semibold tracking-tight mt-1">Automation rules</h1>
          <p className="text-sm text-muted-foreground mt-0.5">
            Define keyword triggers, cooldown windows, tracked redirect links, and Private Reply templates.
          </p>
        </div>
        <Button variant="primary" onClick={openModalNew}>
          <Plus className="size-4" />
          New rule
        </Button>
      </div>

      <Card className="overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full border-collapse text-sm">
            <thead>
              <tr className="border-b border-border bg-muted/30">
                <th className="px-4 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Rule
                </th>
                <th className="px-4 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Trigger
                </th>
                <th className="px-4 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Scope
                </th>
                <th className="px-4 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Tracked link
                </th>
                <th className="px-4 py-2.5 text-left font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Status
                </th>
                <th className="px-4 py-2.5 text-right font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-muted-foreground">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody>
              {rules.map((rule) => (
                <tr key={rule.id} className="border-t border-border hover:bg-muted/30 transition-colors">
                  <td className="px-4 py-3">
                    <p className="font-semibold text-[13px] text-foreground">{rule.name}</p>
                    <p className="text-xs text-muted-foreground mt-0.5 line-clamp-1 max-w-[190px]">
                      {rule.dm_message}
                    </p>
                  </td>
                  <td className="px-4 py-3">
                    <span className="font-mono text-[11px] uppercase text-muted-foreground">
                      {rule.match_mode}
                    </span>
                    <p className="text-xs text-foreground mt-0.5 font-mono truncate max-w-[140px]">
                      {rule.match_mode === "any" ? "*" : rule.keywords.join(", ")}
                    </p>
                  </td>
                  <td className="px-4 py-3 font-mono text-xs text-muted-foreground whitespace-nowrap">
                    {rule.post_id ? `post ${rule.post_id.slice(-8)}` : "All posts"}
                    <div className="text-[11px] text-muted-foreground/80">
                      {rule.delay_seconds}s · {rule.cooldown_hours}h cd
                    </div>
                  </td>
                  <td className="px-4 py-3 whitespace-nowrap">
                    {rule.tracked_slug ? (
                      <button
                        type="button"
                        onClick={() => copyTracked(rule.tracked_slug!)}
                        className="inline-flex items-center gap-1.5 rounded-[6px] border border-border bg-muted/40 px-2 py-1 font-mono text-[11px] text-foreground hover:bg-muted cursor-pointer transition-colors"
                      >
                        /r/{rule.tracked_slug}
                        {copiedSlug === rule.tracked_slug ? (
                          <Check className="size-3 text-success" />
                        ) : (
                          <Copy className="size-3 text-muted-foreground" />
                        )}
                      </button>
                    ) : (
                      <span className="text-xs text-muted-foreground">—</span>
                    )}
                  </td>
                  <td className="px-4 py-3 whitespace-nowrap">
                    <button
                      type="button"
                      onClick={() => void onToggleRule(rule)}
                      className="cursor-pointer"
                      title="Toggle rule"
                    >
                      <StatusBadge
                        label={rule.enabled ? "Active" : "Paused"}
                        tone={rule.enabled ? "success" : "neutral"}
                      />
                    </button>
                  </td>
                  <td className="px-4 py-3 text-right whitespace-nowrap">
                    <div className="inline-flex items-center gap-1">
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => openModalForEdit(rule)}
                        aria-label="Edit rule"
                      >
                        <Pencil className="size-3.5" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => void onDeleteRule(rule.id)}
                        aria-label="Delete rule"
                        className="hover:text-danger"
                      >
                        <Trash2 className="size-3.5" />
                      </Button>
                    </div>
                  </td>
                </tr>
              ))}
              {rules.length === 0 && (
                <tr>
                  <td colSpan={6} className="px-5 py-12 text-center text-sm text-muted-foreground">
                    No automation rules yet. Create your first rule to start replying to comments.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </Card>

      <Modal
        open={createModalOpen}
        wide
        onClose={handleClose}
        title={editing ? `Edit rule: ${editing.name}` : "Create automation rule"}
        subtitle="Regex patterns are compiled and validated eagerly on save."
      >
        <form onSubmit={handleSubmit} className="grid grid-cols-1 lg:grid-cols-5 gap-6">
          <div className="lg:col-span-3 space-y-3.5">
            <div className="space-y-1">
              <label className="text-xs font-medium text-muted-foreground">Rule name</label>
              <Input
                required
                placeholder="SwiftDL release link"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
              />
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">Match mode</label>
                <Select
                  value={form.match_mode}
                  onChange={(e) => setForm({ ...form, match_mode: e.target.value as MatchMode })}
                >
                  <option value="contains">Contains</option>
                  <option value="exact">Exact</option>
                  <option value="regex">Regex (RE2)</option>
                  <option value="any">Any comment</option>
                </Select>
              </div>
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">
                  Post ID <span className="font-normal">(optional)</span>
                </label>
                <Input
                  placeholder="All posts if blank"
                  value={form.post_id}
                  onChange={(e) => setForm({ ...form, post_id: e.target.value })}
                />
              </div>
            </div>

            {form.match_mode !== "any" && (
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">
                  Keywords <span className="font-normal">(comma separated)</span>
                </label>
                <Input
                  required
                  placeholder="link, guide, dm"
                  value={keywordsRaw}
                  onChange={(e) => setKeywordsRaw(e.target.value)}
                />
              </div>
            )}

            <div className="space-y-1">
              <label className="text-xs font-medium text-muted-foreground">
                DM message <span className="font-mono text-[10px]">{"{{username}} {{link}}"}</span>
              </label>
              <Textarea
                required
                value={form.dm_message}
                onChange={(e) => setForm({ ...form, dm_message: e.target.value })}
              />
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">
                  Tracked URL <span className="font-normal">(optional)</span>
                </label>
                <Input
                  placeholder="https://swiftdl.harshhh.me"
                  value={form.link_url}
                  onChange={(e) => setForm({ ...form, link_url: e.target.value })}
                />
              </div>
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">
                  Public comment reply
                </label>
                <Input
                  placeholder="Sent to your DMs!"
                  value={form.public_reply_text}
                  onChange={(e) => setForm({ ...form, public_reply_text: e.target.value })}
                />
              </div>
            </div>

            <div className="grid grid-cols-3 gap-3">
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">Delay (s)</label>
                <Input
                  type="number"
                  min={0}
                  value={form.delay_seconds}
                  onChange={(e) => setForm({ ...form, delay_seconds: Number(e.target.value) })}
                />
              </div>
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">Cooldown (h)</label>
                <Input
                  type="number"
                  min={0}
                  value={form.cooldown_hours}
                  onChange={(e) => setForm({ ...form, cooldown_hours: Number(e.target.value) })}
                />
              </div>
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">Priority</label>
                <Input
                  type="number"
                  value={form.priority}
                  onChange={(e) => setForm({ ...form, priority: Number(e.target.value) })}
                />
              </div>
            </div>

            {error && (
              <p className="rounded-[8px] border border-danger/30 bg-danger/10 px-3 py-2 text-xs text-danger">
                {error}
              </p>
            )}

            <div className="flex items-center justify-end gap-2 pt-2">
              <Button variant="outline" onClick={handleClose}>
                Cancel
              </Button>
              <Button type="submit" variant="primary" disabled={saving}>
                {saving ? "Saving…" : editing ? "Save changes" : "Create rule"}
              </Button>
            </div>
          </div>

          <div className="lg:col-span-2 flex flex-col gap-3">
            <p className="font-mono text-[10px] font-semibold uppercase tracking-[0.12em] text-muted-foreground">
              Live thread preview
            </p>
            <DmPreview
              accountUsername={accountUsername}
              commenterUsername="alex"
              commentText={keywordsRaw.split(",")[0]?.trim() || "guide"}
              publicReplyText={form.public_reply_text}
              dmText={renderPreviewTemplate(
                form.dm_message,
                "alex",
                keywordsRaw.split(",")[0]?.trim() || "guide",
                form.link_url || "https://replyflow.app/r/demo",
              )}
            />
          </div>
        </form>
      </Modal>
    </div>
  );
}
