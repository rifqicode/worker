import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { useMutation, useQuery } from "@tanstack/react-query";
import { getJob, retryJob } from "@/lib/api/jobs";
import { listQueues, retryQueueById } from "@/lib/api/queues";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { JobStatusBadge, QueueStatusBadge } from "@/components/shared/status-badge";
import { JsonViewer } from "@/components/shared/json-viewer";

export function JobDetailPage() {
  const { id = "" } = useParams();
  const [reason, setReason] = useState("");
  const [actionMessage, setActionMessage] = useState("");
  const [queueActionMessage, setQueueActionMessage] = useState("");
  const [retryingQueueId, setRetryingQueueId] = useState("");
  const [queuePage, setQueuePage] = useState(1);
  const [queueLimit] = useState(20);

  const query = useQuery({
    queryKey: ["job", id],
    queryFn: () => getJob(id),
    enabled: Boolean(id),
  });

  const queuesQuery = useQuery({
    queryKey: ["job-queues", id, queuePage, queueLimit],
    queryFn: () => listQueues({ job_id: id, page: queuePage, limit: queueLimit }),
    enabled: Boolean(id),
  });

  useEffect(() => {
    setQueuePage(1);
  }, [id]);

  const queueRetryMutation = useMutation({
    mutationFn: (queueId: string) => retryQueueById(queueId),
    onSuccess: (_, queueId) => {
      setQueueActionMessage(`Queue ${queueId} retried successfully.`);
      queuesQuery.refetch();
      query.refetch();
    },
    onError: (err) => {
      setQueueActionMessage(err instanceof Error ? err.message : "Queue retry failed");
    },
    onSettled: () => {
      setRetryingQueueId("");
    },
  });

  async function onRetry() {
    setActionMessage("");
    try {
      await retryJob(id, reason);
      setActionMessage("Retry sent successfully.");
      query.refetch();
    } catch (err) {
      setActionMessage(err instanceof Error ? err.message : "Retry failed");
    }
  }

  function onRetryQueue(queueId: string) {
    setQueueActionMessage("");
    setRetryingQueueId(queueId);
    queueRetryMutation.mutate(queueId);
  }

  const queueTotal = queuesQuery.data?.total ?? 0;
  const queuePageCount = Math.max(1, Math.ceil(queueTotal / queueLimit));

  function gotoQueuePage(nextPage: number) {
    const normalized = Math.min(queuePageCount, Math.max(1, nextPage));
    setQueuePage(normalized);
  }

  if (query.isLoading) return <p className="text-slate-400">Loading job...</p>;
  if (query.error) return <p className="text-rose-400">{(query.error as Error).message}</p>;

  const job = query.data?.job;
  const summary = query.data?.queue_summary;
  if (!job || !summary) return <p className="text-slate-400">No job data</p>;

  return (
    <div className="grid gap-4">
      <div className="grid gap-4 md:grid-cols-3">
        <Card className="md:col-span-2">
          <CardHeader>
            <h1 className="text-lg font-semibold text-slate-100">Job {job.runner} ({job.id})</h1>
          </CardHeader>
          <CardContent className="space-y-3">
            <p className="text-sm">Status: <JobStatusBadge status={job.status} /></p>
            <p className="text-sm text-slate-300">Runner: {job.runner}</p>
            <p className="text-sm text-slate-300">Priority: {job.priority ?? "-"}</p>
            <p className="text-sm text-slate-300">Created: {new Date(job.created_at).toLocaleString()}</p>
            {job.error_message ? <p className="text-sm text-rose-400">Error: {job.error_message}</p> : null}
            <JsonViewer value={job.source ?? {}} />
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <h2 className="font-semibold text-slate-100">Queue Summary</h2>
          </CardHeader>
          <CardContent className="space-y-2 text-sm text-slate-300">
            <p>Total: {summary.total}</p>
            <p>Created: {summary.created}</p>
            <p>Published: {summary.published}</p>
            <p>Failed: {summary.failed}</p>

            <div className="pt-3">
              <Input placeholder="Retry reason (optional)" value={reason} onChange={(e) => setReason(e.target.value)} />
              <Button className="mt-2 w-full" onClick={onRetry} type="button">
                Retry Job
              </Button>
              {actionMessage ? <p className="mt-2 text-xs text-slate-400">{actionMessage}</p> : null}
            </div>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <h2 className="text-lg font-semibold text-slate-100">Queues for This Job</h2>
        </CardHeader>
        <CardContent>
          {queuesQuery.isLoading ? <p className="text-slate-400">Loading queues...</p> : null}
          {queuesQuery.error ? <p className="text-rose-400">{(queuesQuery.error as Error).message}</p> : null}

          {!queuesQuery.isLoading && !queuesQuery.error ? (
            <>
              <div className="overflow-x-auto">
                <table className="min-w-275 w-full table-fixed text-sm">
                  <thead>
                    <tr className="border-b border-slate-800 text-left text-slate-400">
                      <th className="w-47.5 py-2">ID</th>
                      <th className="w-23 py-2">Status</th>
                      <th className="w-95 py-2">Data (Payload)</th>
                      <th className="w-17.5 py-2 text-center">Attempt</th>
                      <th className="w-105 py-2">Result</th>
                      <th className="w-32.5 py-2">Created At</th>
                      <th className="w-22.5 py-2">Action</th>
                    </tr>
                  </thead>
                  <tbody>
                    {queuesQuery.data?.items.map((queue) => (
                      <tr key={queue.id} className="border-b border-slate-900 align-top text-left">
                        <td className="py-2 break-all text-slate-300">
                          {queue.id}
                        </td>
                        <td className="py-2"><QueueStatusBadge status={queue.status} /></td>
                        <td className="py-2">
                          <JsonViewer value={queue.data} mode="wrap" className="max-w-95" />
                        </td>
                        <td className="py-2 text-center text-slate-300">{queue.attempts}</td>
                        <td className="py-2 text-slate-300">
                          {
                            queue.result ? 
                              <JsonViewer value={queue.result} mode="wrap" className="max-w-105" /> :
                              "-"
                          }
                        </td>
                        <td className="py-2 text-slate-400">{new Date(queue.created_at).toLocaleString()}</td>
                        <td className="py-2">
                          <Button
                            type="button"
                            variant="outline"
                            onClick={() => onRetryQueue(queue.id)}
                            disabled={queue.status !== "failed" || retryingQueueId === queue.id}
                          >
                            {retryingQueueId === queue.id ? "Retrying..." : "Retry"}
                          </Button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {queuesQuery.data?.items.length === 0 ? (
                <p className="text-sm text-slate-500">No queues found for this job.</p>
              ) : null}

              {queuesQuery.data?.items.length ? (
                <div className="mt-4 flex items-center justify-between border-t border-slate-800 pt-3">
                  <p className="text-xs text-slate-500">
                    Showing {(queuePage - 1) * queueLimit + 1} - {Math.min(queuePage * queueLimit, queueTotal)} of {queueTotal} queues
                  </p>
                  <div className="flex items-center gap-2">
                    <Button
                      variant="ghost"
                      type="button"
                      onClick={() => gotoQueuePage(queuePage - 1)}
                      disabled={queuePage <= 1}
                    >
                      Prev
                    </Button>
                    <span className="inline-flex min-w-8 items-center justify-center rounded bg-slate-800 px-2 text-xs">
                      {queuePage}
                    </span>
                    <Button
                      variant="ghost"
                      type="button"
                      onClick={() => gotoQueuePage(queuePage + 1)}
                      disabled={queuePage >= queuePageCount}
                    >
                      Next
                    </Button>
                  </div>
                </div>
              ) : null}

              {queueActionMessage ? <p className="mt-3 text-xs text-slate-400">{queueActionMessage}</p> : null}
            </>
          ) : null}
        </CardContent>
      </Card>
    </div>
  );
}
