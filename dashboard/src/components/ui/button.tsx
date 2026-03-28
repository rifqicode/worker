import { cva, type VariantProps } from "class-variance-authority";
import type { ButtonHTMLAttributes } from "react";
import { cn } from "@/lib/utils";

const buttonVariants = cva(
  "inline-flex items-center justify-center rounded-lg text-sm font-semibold transition disabled:pointer-events-none disabled:opacity-50",
  {
    variants: {
      variant: {
        default: "bg-[var(--accent)] px-4 py-2 text-[var(--accent-text)] hover:opacity-90",
        outline: "border border-[var(--border)] px-4 py-2 text-[var(--text)] hover:bg-[var(--panel-soft)]",
        ghost: "px-4 py-2 text-[var(--text)] hover:bg-[var(--panel-soft)]",
        danger: "bg-rose-600 px-4 py-2 text-white hover:bg-rose-500",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  },
);

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & VariantProps<typeof buttonVariants>;

export function Button({ className, variant, ...props }: ButtonProps) {
  return <button className={cn(buttonVariants({ variant }), className)} {...props} />;
}
