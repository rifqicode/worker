import type { InputHTMLAttributes } from "react";
import { cn } from "@/lib/utils";

type Props = InputHTMLAttributes<HTMLInputElement>;

export function Input({ className, ...props }: Props) {
  return (
    <input
      className={cn(
        "h-10 w-full rounded-lg border border-(--border) bg-(--panel-soft) px-3 text-sm text-(--text) outline-none ring-(--accent) placeholder:text-(--muted) focus:ring-2",
        className,
      )}
      {...props}
    />
  );
}
