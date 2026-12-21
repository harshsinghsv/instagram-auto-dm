import { useEffect, useState } from "react";
import { Search, LayoutDashboard, Workflow, Package, FlaskConical, ScrollText, ShieldCheck, ArrowRight } from "lucide-react";
import { cn } from "@/lib/cn";

export type NavRoute = "dashboard" | "rules" | "catalog" | "simulator" | "logs" | "accounts";

const ITEMS: { id: NavRoute; label: string; group: string; icon: typeof LayoutDashboard }[] = [
  { id: "dashboard", label: "Dashboard", group: "Overview", icon: LayoutDashboard },
  { id: "rules", label: "Automation Rules", group: "Automations", icon: Workflow },
  { id: "catalog", label: "Products & Templates", group: "Automations", icon: Package },
  { id: "simulator", label: "Webhook Simulator", group: "Automations", icon: FlaskConical },
  { id: "logs", label: "Delivery Logs", group: "Operations", icon: ScrollText },
  { id: "accounts", label: "IG Accounts & Security", group: "Operations", icon: ShieldCheck },
];

export function CommandPalette({
  open,
  onClose,
  onNavigate,
  onNewRule,
}: {
  open: boolean;
  onClose: () => void;
  onNavigate: (route: NavRoute) => void;
  onNewRule: () => void;
}) {
  const [query, setQuery] = useState("");

  useEffect(() => {
    if (open) setQuery("");
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  if (!open) return null;

  const q = query.trim().toLowerCase();
  const filtered = ITEMS.filter(
    (it) => !q || it.label.toLowerCase().includes(q) || it.group.toLowerCase().includes(q),
  );

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center pt-[14vh] p-4 bg-black/60 backdrop-blur-[2px]"
      onMouseDown={onClose}
    >
      <div
        className="card-surface w-full max-w-md rounded-[14px] ring-1 ring-foreground/15 overflow-hidden shadow-2xl"
        onMouseDown={(e) => e.stopPropagation()}
      >
        <div className="flex items-center gap-2.5 px-3.5 h-12 border-b border-border">
          <Search className="size-4 text-muted-foreground shrink-0" />
          <input
            autoFocus
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Jump to page or action…"
            className="flex-1 bg-transparent text-sm text-foreground placeholder:text-muted-foreground focus:outline-none"
          />
          <kbd className="rounded-[5px] border border-border bg-muted px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground">
            ESC
          </kbd>
        </div>

        <div className="p-2 max-h-[320px] overflow-y-auto space-y-0.5">
          {filtered.map((item) => {
            const Icon = item.icon;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => {
                  onNavigate(item.id);
                  onClose();
                }}
                className={cn(
                  "w-full flex items-center gap-2.5 px-2.5 py-2 rounded-[8px] text-sm text-foreground hover:bg-muted transition-colors cursor-pointer text-left",
                )}
              >
                <Icon className="size-4 text-muted-foreground" />
                <span className="flex-1">{item.label}</span>
                <span className="text-[11px] font-mono text-muted-foreground">{item.group}</span>
              </button>
            );
          })}

          {(!q || "new rule create automation".includes(q)) && (
            <button
              type="button"
              onClick={() => {
                onNewRule();
                onClose();
              }}
              className="w-full flex items-center gap-2.5 px-2.5 py-2 rounded-[8px] text-sm text-foreground hover:bg-muted transition-colors cursor-pointer text-left mt-1 border-t border-border pt-2.5"
            >
              <ArrowRight className="size-4 text-muted-foreground" />
              <span className="flex-1 font-medium">Create automation rule</span>
              <span className="text-[11px] font-mono text-muted-foreground">Action</span>
            </button>
          )}

          {filtered.length === 0 && (
            <p className="text-xs text-muted-foreground text-center py-6">No matching commands.</p>
          )}
        </div>
      </div>
    </div>
  );
}
