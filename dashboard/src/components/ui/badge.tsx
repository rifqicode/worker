import type { HTMLAttributes } from "react";
import { cn } from "@/lib/utils";

type BadgeVariant = "ok" | "warn" | "danger" | "neutral" | "processing";

const map: Record<BadgeVariant, string> = {
  ok: "border-emerald-500/40 bg-emerald-500/10 text-emerald-400",
  warn: "border-amber-500/40 bg-amber-500/10 text-amber-400",
  danger: "border-rose-500/40 bg-rose-500/10 text-rose-400",
  neutral: "border-[var(--border)] bg-[var(--panel-soft)] text-[var(--muted)]",
  processing: "border-blue-500/40 bg-blue-500/10 text-blue-400",
};

export function Badge({ className, children, ...props }: HTMLAttributes<HTMLSpanElement> & { variant?: BadgeVariant }) {
  const { variant = "neutral", ...rest } = props as HTMLAttributes<HTMLSpanElement> & { variant?: BadgeVariant };
  return (
    <span
      className={cn("inline-flex items-center rounded-full border px-2 py-0.5 text-xs font-medium", map[variant], className)}
      {...rest}
    >
      {children}
    </span>
  );
}
