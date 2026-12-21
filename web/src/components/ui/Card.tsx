import type { HTMLAttributes } from "react";
import { cn } from "@/lib/cn";

export function Card({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      className={cn(
        "card-surface rounded-[14px] ring-1 ring-foreground/10",
        className,
      )}
      {...props}
    />
  );
}
