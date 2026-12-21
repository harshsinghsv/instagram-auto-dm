import { cn } from "@/lib/cn";

type Tone = "success" | "warning" | "danger" | "neutral";

const TONE_MAP: Record<Tone, { wrap: string; dot: string }> = {
  success: {
    wrap: "border-success/20 bg-success/10 text-success",
    dot: "bg-success",
  },
  warning: {
    wrap: "border-warning/20 bg-warning/10 text-warning",
    dot: "bg-warning",
  },
  danger: {
    wrap: "border-danger/20 bg-danger/10 text-danger",
    dot: "bg-danger",
  },
  neutral: {
    wrap: "border-border bg-muted text-muted-foreground",
    dot: "bg-muted-foreground",
  },
};

export function StatusBadge({ label, tone }: { label: string; tone: Tone }) {
  const styles = TONE_MAP[tone];
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full border px-2 py-0.5 text-xs font-medium",
        styles.wrap,
      )}
    >
      <span className={cn("size-1.5 rounded-full", styles.dot)} />
      {label}
    </span>
  );
}
