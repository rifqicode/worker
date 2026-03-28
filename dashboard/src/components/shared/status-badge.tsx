import { Badge } from "@/components/ui/badge";

export function JobStatusBadge({ status }: { status: string }) {
  if (status === "published") return <Badge variant="ok">{status}</Badge>;
  if (status === "failed" || status === "extract_failed") return <Badge variant="danger">{status}</Badge>;
  if (status === "extracting" || status === "publishing") return <Badge variant="warn">{status}</Badge>;
  if (status === "created") return <Badge variant="neutral">{status}</Badge>;
  if (status === "processing") return <Badge variant="processing">{status}</Badge>;

  return <Badge variant="neutral">{status}</Badge>;
}

export function QueueStatusBadge({ status }: { status: string }) {
  if (status === "published") return <Badge variant="ok">{status}</Badge>;
  if (status === "failed") return <Badge variant="danger">{status}</Badge>;
  if (status === "created") return <Badge variant="warn">{status}</Badge>;
  return <Badge variant="neutral">{status}</Badge>;
}
