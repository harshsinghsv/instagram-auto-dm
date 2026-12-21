import { useEffect, useState, type ReactNode } from "react";
import {
  ChevronRight,
  FlaskConical,
  LayoutDashboard,
  LogOut,
  Moon,
  Package,
  PanelLeft,
  ScrollText,
  Search,
  Send,
  ShieldCheck,
  Sun,
  Workflow,
} from "lucide-react";
import { useTheme } from "@/context/ThemeContext";
import { useAuth } from "@/context/AuthContext";
import { cn } from "@/lib/cn";
import { initials } from "@/lib/format";
import { Button } from "@/components/ui/Button";
import { CommandPalette, type NavRoute } from "./CommandPalette";

interface AppShellProps {
  route: NavRoute;
  onNavigate: (route: NavRoute) => void;
  onNewRule: () => void;
  workspaceHandle: string;
  activeRulesCount: number;
  failedCount: number;
  children: ReactNode;
}

const ROUTE_LABELS: Record<NavRoute, string> = {
  dashboard: "Dashboard",
  rules: "Automation Rules",
  catalog: "Products & Templates",
  simulator: "Simulator",
  logs: "Delivery Logs",
  accounts: "Accounts & Security",
};

export function AppShell({
  route,
  onNavigate,
  onNewRule,
  workspaceHandle,
  activeRulesCount,
  failedCount,
  children,
}: AppShellProps) {
  const { theme, toggleTheme } = useTheme();
  const { session, logout } = useAuth();
  const [collapsed, setCollapsed] = useState(false);
  const [cmdOpen, setCmdOpen] = useState(false);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setCmdOpen((prev) => !prev);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const groups: {
    title: string;
    items: {
      id: NavRoute;
      label: string;
      icon: typeof LayoutDashboard;
      badge?: number;
      badgeTone?: "pill" | "muted";
    }[];
  }[] = [
    {
      title: "Overview",
      items: [{ id: "dashboard", label: "Dashboard", icon: LayoutDashboard }],
    },
    {
      title: "Automations",
      items: [
        {
          id: "rules",
          label: "Rules",
          icon: Workflow,
          badge: activeRulesCount || undefined,
          badgeTone: "muted",
        },
        { id: "catalog", label: "Catalog", icon: Package },
        { id: "simulator", label: "Simulator", icon: FlaskConical },
      ],
    },
    {
      title: "Operations",
      items: [
        {
          id: "logs",
          label: "Delivery Logs",
          icon: ScrollText,
          badge: failedCount || undefined,
          badgeTone: failedCount > 0 ? "pill" : "muted",
        },
        { id: "accounts", label: "Accounts", icon: ShieldCheck },
      ],
    },
  ];

  return (
    <div className="min-h-screen flex bg-background text-foreground">
      {/* Left Sidebar (AdminDeck 256px / collapsed 48px) */}
      <aside
        className={cn(
          "hidden md:flex flex-col shrink-0 bg-sidebar text-sidebar-foreground border-r border-sidebar-border sticky top-0 h-screen transition-[width] duration-200",
          collapsed ? "w-[56px]" : "w-[256px]",
        )}
      >
        {/* Brand / Workspace header */}
        <div className="h-[57px] px-3 flex items-center gap-2.5 border-b border-sidebar-border">
          <div className="flex size-8 shrink-0 items-center justify-center rounded-[9px] bg-primary text-primary-foreground">
            <Send className="size-4" />
          </div>
          {!collapsed && (
            <div className="min-w-0 flex-1">
              <p className="text-sm font-semibold leading-tight truncate">ReplyFlow</p>
              <p className="text-[11px] text-muted-foreground leading-tight truncate">
                @{workspaceHandle || "unlinked"}
              </p>
            </div>
          )}
        </div>

        {/* Navigation groups */}
        <nav className="flex-1 overflow-y-auto px-2.5 py-3 space-y-5">
          {groups.map((group) => (
            <div key={group.title}>
              {!collapsed && (
                <p className="px-2.5 mb-1.5 text-[11px] font-medium text-muted-foreground">
                  {group.title}
                </p>
              )}
              <div className="space-y-0.5">
                {group.items.map((item) => {
                  const Icon = item.icon;
                  const active = route === item.id;
                  return (
                    <button
                      key={item.id}
                      type="button"
                      onClick={() => onNavigate(item.id)}
                      title={collapsed ? item.label : undefined}
                      className={cn(
                        "w-full flex items-center gap-2.5 h-8 rounded-[8px] px-2.5 text-[13px] font-medium transition-colors cursor-pointer",
                        active
                          ? "bg-sidebar-accent text-foreground"
                          : "text-muted-foreground hover:bg-sidebar-accent/70 hover:text-foreground",
                        collapsed && "justify-center px-0",
                      )}
                    >
                      <Icon className="size-4 shrink-0" />
                      {!collapsed && (
                        <>
                          <span className="flex-1 text-left truncate">{item.label}</span>
                          {item.badge !== undefined && (
                            <span
                              className={cn(
                                "font-mono text-[11px] tabular-nums",
                                item.badgeTone === "pill"
                                  ? "rounded-full bg-primary text-primary-foreground px-1.5 py-0.5 leading-none font-semibold"
                                  : "text-muted-foreground",
                              )}
                            >
                              {item.badge}
                            </span>
                          )}
                        </>
                      )}
                    </button>
                  );
                })}
              </div>
            </div>
          ))}
        </nav>

        {/* User footer */}
        <div className="p-2.5 border-t border-sidebar-border">
          <div className={cn("flex items-center gap-2.5 px-1.5 py-1.5", collapsed && "justify-center px-0")}>
            <div className="flex size-8 shrink-0 items-center justify-center rounded-full bg-muted text-xs font-semibold text-foreground">
              {initials(session?.name || "H")}
            </div>
            {!collapsed && (
              <div className="min-w-0 flex-1">
                <p className="text-[13px] font-medium leading-tight truncate">
                  {session?.name}
                </p>
                <p className="text-[11px] text-muted-foreground leading-tight truncate">
                  {session?.email}
                </p>
              </div>
            )}
            {!collapsed && (
              <Button variant="ghost" size="icon" onClick={logout} title="Sign out" aria-label="Sign out">
                <LogOut className="size-3.5" />
              </Button>
            )}
          </div>
        </div>
      </aside>

      {/* Main Column */}
      <div className="flex-1 min-w-0 flex flex-col">
        {/* Sticky 57px Header */}
        <header className="sticky top-0 z-30 h-[57px] bg-background/80 backdrop-blur-sm border-b border-border px-4 sm:px-6 flex items-center justify-between gap-4">
          <div className="flex items-center gap-2.5 min-w-0">
            <Button
              variant="ghost"
              size="icon"
              onClick={() => setCollapsed((c) => !c)}
              className="hidden md:inline-flex"
              aria-label="Toggle sidebar"
            >
              <PanelLeft className="size-4" />
            </Button>
            <div className="flex items-center gap-1.5 text-sm min-w-0">
              <span className="text-muted-foreground truncate hidden sm:inline">
                @{workspaceHandle || "workspace"}
              </span>
              <ChevronRight className="size-3.5 text-muted-foreground/60 hidden sm:inline shrink-0" />
              <span className="font-medium text-foreground truncate">{ROUTE_LABELS[route]}</span>
              {session?.demo && (
                <span className="ml-2 rounded-full border border-warning/30 bg-warning/10 px-2 py-0.5 font-mono text-[10px] font-semibold uppercase tracking-[0.06em] text-warning">
                  Demo Data
                </span>
              )}
            </div>
          </div>

          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={() => setCmdOpen(true)}
              className="hidden sm:flex items-center gap-2 h-8 w-[200px] lg:w-[240px] rounded-[8px] border border-border bg-background dark:border-input dark:bg-input/30 px-2.5 text-xs text-muted-foreground hover:text-foreground transition-colors cursor-pointer"
            >
              <Search className="size-3.5 shrink-0" />
              <span className="flex-1 text-left">Search…</span>
              <kbd className="rounded-[4px] border border-border bg-muted px-1.5 py-0.5 font-mono text-[10px]">
                Ctrl K
              </kbd>
            </button>

            <Button
              variant="outline"
              size="icon"
              onClick={toggleTheme}
              aria-label="Toggle theme"
              title="Toggle theme"
            >
              {theme === "dark" ? <Sun className="size-4" /> : <Moon className="size-4" />}
            </Button>

            <button
              type="button"
              onClick={() => onNavigate("accounts")}
              className="flex size-8 items-center justify-center rounded-full bg-muted text-xs font-semibold text-foreground cursor-pointer hover:ring-2 hover:ring-foreground/15 transition-shadow"
              title={session?.email}
            >
              {initials(session?.name || "H")}
            </button>
          </div>
        </header>

        {/* Mobile bottom nav */}
        <div className="flex md:hidden items-center gap-1 px-3 py-2 border-b border-border overflow-x-auto bg-sidebar">
          {(["dashboard", "rules", "catalog", "simulator", "logs", "accounts"] as NavRoute[]).map((id) => (
            <button
              key={id}
              type="button"
              onClick={() => onNavigate(id)}
              className={cn(
                "px-2.5 py-1 rounded-[8px] text-xs font-medium whitespace-nowrap cursor-pointer",
                route === id ? "bg-sidebar-accent text-foreground" : "text-muted-foreground",
              )}
            >
              {ROUTE_LABELS[id]}
            </button>
          ))}
        </div>

        {/* Content */}
        <main className="flex-1 px-4 sm:px-6 py-6 max-w-[1400px] w-full mx-auto">
          {children}
        </main>
      </div>

      <CommandPalette
        open={cmdOpen}
        onClose={() => setCmdOpen(false)}
        onNavigate={onNavigate}
        onNewRule={onNewRule}
      />
    </div>
  );
}
