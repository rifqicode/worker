import { cn } from "@/lib/utils";

type JsonViewerProps = {
  value: unknown;
  mode?: "scroll" | "wrap";
  className?: string;
};

export function JsonViewer({ value, mode = "scroll", className }: JsonViewerProps) {
  return (
    <pre
      className={cn(
        "rounded-lg border border-slate-800 bg-slate-950 p-3 text-xs text-slate-300",
        mode === "wrap" ? "whitespace-pre-wrap wrap-break-word" : "overflow-x-auto whitespace-pre",
        className,
      )}
    >
      {JSON.stringify(value, null, 2)}
    </pre>
  );
}
