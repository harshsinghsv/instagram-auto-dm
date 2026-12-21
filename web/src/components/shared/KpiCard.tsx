import { ArrowUpRight, type LucideIcon } from "lucide-react";
import { Card } from "@/components/ui/Card";
import { cn } from "@/lib/cn";

type Accent = "blue" | "orange" | "violet" | "emerald";

const ACCENT_MAP: Record<Accent, string> = {
  blue: "bg-blue-500/10 text-blue-700 dark:text-blue-400",
  orange: "bg-orange-500/10 text-orange-800 dark:text-orange-400",
  violet: "bg-violet-500/10 text-violet-700 dark:text-violet-400",
  emerald: "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400",
};

interface KpiCardProps {
  label: string;
  value: string;
  subtitle: string;
  icon: LucideIcon;
  accent: Accent;
  onClick?: () => void;
}

export function KpiCard({ label, value, subtitle, icon: Icon, accent, onClick }: KpiCardProps) {
  return (
    <Card
      className={cn(
        "group relative p-4 transition-colors",
        onClick && "cursor-pointer hover:bg-muted/40",
      )}
      onClick={onClick}
    >
      <div className="flex items-start gap-3">
        <div
          className={cn(
            "flex size-10 shrink-0 items-center justify-center rounded-[10px]",
            ACCENT_MAP[accent],
          )}
        >
          <Icon className="size-[18px]" />
        </div>
        <div className="min-w-0 flex-1">
          <div className="flex items-start justify-between gap-2">
            <p className="truncate text-[13px] font-medium text-muted-foreground">{label}</p>
            <ArrowUpRight className="size-4 shrink-0 text-muted-foreground/70 transition-transform group-hover:-translate-y-0.5 group-hover:translate-x-0.5 group-hover:text-foreground" />
          </div>
          <p className="mt-0.5 text-2xl font-semibold tracking-tight tabular-nums text-foreground">
            {value}
          </p>
          <p className="mt-0.5 truncate text-xs text-muted-foreground">{subtitle}</p>
        </div>
      </div>
    </Card>
  );
}
