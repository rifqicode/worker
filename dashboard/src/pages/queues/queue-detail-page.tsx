import { Link, useParams } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { getQueue } from "@/lib/api/queues";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { QueueStatusBadge } from "@/components/shared/status-badge";
import { JsonViewer } from "@/components/shared/json-viewer";

export function QueueDetailPage() {
  const { id = "" } = useParams();
  const query = useQuery({
    queryKey: ["queue", id],
    queryFn: () => getQueue(id),
    enabled: Boolean(id),
  });

  if (query.isLoading) return <p className="text-slate-400">Loading queue...</p>;
  if (query.error) return <p className="text-rose-400">{(query.error as Error).message}</p>;
  if (!query.data) return <p className="text-slate-400">Queue not found.</p>;

  const queue = query.data;

  return (
    <Card>
      <CardHeader>
        <h1 className="text-lg font-semibold text-slate-100">Queue {queue.id}</h1>
      </CardHeader>
      <CardContent className="space-y-3 text-sm text-slate-300">
        <p>Status: <QueueStatusBadge status={queue.status} /></p>
        <p>Topic: {queue.topic}</p>
        <p>Runner: {queue.runner}</p>
        <p>Priority: {queue.priority}</p>
        <p>Attempts: {queue.attempts}</p>
        <p>Created: {new Date(queue.created_at).toLocaleString()}</p>
        {queue.published_at ? <p>Published: {new Date(queue.published_at).toLocaleString()}</p> : null}
        {queue.error_message ? <p className="text-rose-400">Error: {queue.error_message}</p> : null}
        <JsonViewer value={queue.data} />
        <Link to={`/jobs/${queue.job_id}`} className="text-sky-300 underline">
          Go to parent job
        </Link>
      </CardContent>
    </Card>
  );
}
