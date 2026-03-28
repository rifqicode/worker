import type { TextareaHTMLAttributes } from "react";
import { cn } from "@/lib/utils";

type Props = TextareaHTMLAttributes<HTMLTextAreaElement>;

export function Textarea({ className, ...props }: Props) {
  return (
    <textarea
      className={cn(
        "min-h-36 w-full rounded-lg border border-(--border) bg-(--panel-soft) px-3 py-2 text-sm text-(--text) outline-none ring-(--accent) placeholder:text-(--muted) focus:ring-2",
        className,
      )}
      {...props}
    />
  );
}
