import { useMemo, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { useQueries, useQuery } from "@tanstack/react-query";
import { getJob, listJobs } from "@/lib/api/jobs";
import { Card, CardContent } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { JobStatusBadge } from "@/components/shared/status-badge";

export function JobsPage() {
  const [searchParams, setSearchParams] = useSearchParams();

  const status = searchParams.get("status") ?? "";
  const runner = searchParams.get("runner") ?? "";
  const page = Math.max(1, Number(searchParams.get("page") ?? "1") || 1);
  const limit = Math.min(100, Math.max(1, Number(searchParams.get("limit") ?? "20") || 20));
  const autoRefresh = searchParams.get("refresh") === "1";

  const [statusInput, setStatusInput] = useState(status);
  const [runnerInput, setRunnerInput] = useState(runner);
  const [limitInput, setLimitInput] = useState(String(limit));

  const queryKey = useMemo(
    () => ["jobs", status, runner, page, limit, autoRefresh],
    [status, runner, page, limit, autoRefresh],
  );

  const query = useQuery({
    queryKey,
    queryFn: () => listJobs({ status, runner, page, limit }),
    refetchInterval: autoRefresh ? 5000 : false,
  });

  const visibleJobs = query.data?.items ?? [];

  const jobSummaryQueries = useQueries({
    queries: visibleJobs.map((job) => ({
      queryKey: ["job-summary", job.id],
      queryFn: () => getJob(job.id),
      staleTime: 5000,
      refetchInterval: autoRefresh ? 5000 : false,
    })),
  });

  const queueSummaryByJobId = useMemo(() => {
    const map = new Map<string, { total: number; created: number; published: number; failed: number }>();
    for (let index = 0; index < visibleJobs.length; index += 1) {
      const job = visibleJobs[index];
      const detail = jobSummaryQueries[index]?.data;
      if (!detail?.queue_summary) {
        continue;
      }
      map.set(job.id, {
        total: detail.queue_summary.total,
        created: detail.queue_summary.created,
        published: detail.queue_summary.published,
        failed: detail.queue_summary.failed,
      });
    }
    return map;
  }, [visibleJobs, jobSummaryQueries]);

  const listStats = useMemo(() => {
    const stats = {
      totalVisible: visibleJobs.length,
      singleCount: 0,
      datasourceCount: 0,
      publishedCount: 0,
      failedCount: 0,
      inProgressCount: 0,
    };

    for (const job of visibleJobs) {
      if (job.type === "single") stats.singleCount += 1;
      if (job.type === "datasource") stats.datasourceCount += 1;
      if (job.status === "published") stats.publishedCount += 1;
      if (job.status === "failed" || job.status === "extract_failed") stats.failedCount += 1;
      if (job.status === "extracting" || job.status === "publishing" || job.status === "created") stats.inProgressCount += 1;
    }

    return stats;
  }, [visibleJobs]);

  const runnerStats = useMemo(() => {
    const runnerMap = new Map<string, { total: number; published: number; failed: number }>();

    for (const job of visibleJobs) {
      const key = job.runner || "unknown";
      const current = runnerMap.get(key) ?? { total: 0, published: 0, failed: 0 };
      current.total += 1;
      if (job.status === "published") current.published += 1;
      if (job.status === "failed" || job.status === "extract_failed") current.failed += 1;
      runnerMap.set(key, current);
    }

    return Array.from(runnerMap.entries())
      .map(([runnerName, value]) => ({
        runnerName,
        ...value,
        successRate: value.total > 0 ? Math.round((value.published / value.total) * 100) : 0,
      }))
      .sort((a, b) => b.total - a.total);
  }, [visibleJobs]);

  const total = query.data?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / limit));

  function updateParams(next: Record<string, string>) {
    const merged = new URLSearchParams(searchParams);
    Object.entries(next).forEach(([key, value]) => {
      if (!value) {
        merged.delete(key);
      } else {
        merged.set(key, value);
      }
    });
    setSearchParams(merged);
  }

  function applyFilters() {
    const normalizedLimit = Math.min(100, Math.max(1, Number(limitInput) || 20));
    updateParams({
      status: statusInput,
      runner: runnerInput,
      page: "1",
      limit: String(normalizedLimit),
    });
  }

  function clearFilters() {
    setStatusInput("");
    setRunnerInput("");
    setLimitInput("20");
    updateParams({
      status: "",
      runner: "",
      page: "1",
      limit: "20",
    });
  }

  function gotoPage(nextPage: number) {
    updateParams({ page: String(nextPage) });
  }

  function toggleRefresh() {
    updateParams({ refresh: autoRefresh ? "" : "1" });
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-lg text-slate-300">Monitor and manage high-priority worker distributions.</p>
        <span className="rounded-md border border-emerald-500/30 bg-emerald-500/10 px-3 py-1 text-sm text-emerald-300">
          Auto-refresh {autoRefresh ? "active (5s)" : "off"}
        </span>
      </div>

      <Card>
        <CardContent className="space-y-4 py-4">
          <div className="space-y-1">
            <p className="text-sm font-medium text-slate-200">Filter Jobs</p>
            <p className="text-xs text-slate-500">Use filters below, then apply to refresh current list.</p>
          </div>

          <div className="grid gap-3 md:grid-cols-3">
            <label className="space-y-1">
              <span className="text-xs tracking-wide text-slate-400">Status</span>
              <select
                value={statusInput}
                onChange={(e) => setStatusInput(e.target.value)}
                className="h-10 w-full rounded-lg border border-slate-700 bg-slate-950 px-3 text-sm"
              >
                <option value="">All statuses</option>
                <option value="created">created</option>
                <option value="extracting">extracting</option>
                <option value="extract_failed">extract_failed</option>
                <option value="publishing">publishing</option>
                <option value="published">published</option>
                <option value="failed">failed</option>
              </select>
            </label>

            <label className="space-y-1">
              <span className="text-xs tracking-wide text-slate-400">Runner</span>
              <Input placeholder="e.g. email" value={runnerInput} onChange={(e) => setRunnerInput(e.target.value)} />
            </label>

            <label className="space-y-1">
              <span className="text-xs tracking-wide text-slate-400">Rows per page</span>
              <Input
                placeholder="1 - 100"
                value={limitInput}
                type="number"
                min="1"
                max="100"
                onChange={(e) => setLimitInput(e.target.value)}
              />
            </label>
          </div>

          <div className="flex flex-wrap gap-2 justify-end mt-8">
            <Button onClick={applyFilters} type="button">
              Apply Filters
            </Button>
            <Button onClick={clearFilters} variant="ghost" type="button">
              Reset Filters
            </Button>
            <Button onClick={toggleRefresh} variant={autoRefresh ? "default" : "ghost"} type="button">
              {autoRefresh ? "Disable auto-refresh" : "Enable auto-refresh"}
            </Button>
          </div>
        </CardContent>
      </Card>
      
      <Card>
        <CardContent className="p-0">
          {query.isLoading ? <p className="p-4 text-slate-400">Loading jobs...</p> : null}
          {query.error ? <p className="p-4 text-rose-400">{(query.error as Error).message}</p> : null}
          {!query.isLoading && !query.error ? (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-slate-800 text-left text-slate-400">
                    <th className="px-4 py-3">ID</th>
                    <th className="px-4 py-3">Job Type</th>
                    <th className="px-4 py-3">Status</th>
                    <th className="px-4 py-3">Priority</th>
                    <th className="px-4 py-3">Runner</th>
                    <th className="px-4 py-3">Queue Stats</th>
                    <th className="px-4 py-3">Updated</th>
                    <th className="px-4 py-3">Created</th>
                  </tr>
                </thead>
                <tbody>
                  {query.data?.items.map((job) => (
                    <tr key={job.id} className="border-b border-slate-900/70">
                      <td className="px-4 py-3 pr-2">
                        <Link to={`/jobs/${job.id}`} className="text-sky-300 underline">
                          #{job.id.slice(0, 7)}
                        </Link>
                      </td>
                      <td className="px-4 py-3">{job.type}</td>
                      <td className="px-4 py-3"><JobStatusBadge status={job.status} /></td>
                      <td className="px-4 py-3">{job.priority ?? "-"}</td>
                      <td className="px-4 py-3">{job.runner}</td>
                      <td className="px-4 py-3 text-xs text-slate-300">
                        {queueSummaryByJobId.get(job.id) ? (
                          <span>
                            total {queueSummaryByJobId.get(job.id)?.total} | pub {queueSummaryByJobId.get(job.id)?.published} | fail {queueSummaryByJobId.get(job.id)?.failed}
                          </span>
                        ) : (
                          <span className="text-slate-500">Loading summary...</span>
                        )}
                      </td>
                      <td className="px-4 py-3 text-slate-400">{timeAgo(job.updated_at)}</td>
                      <td className="px-4 py-3 text-slate-400">{new Date(job.created_at).toLocaleString()}</td>
                    </tr>
                  ))}
                </tbody>
              </table>

              <div className="flex items-center justify-between border-t border-slate-800 px-4 py-3">
                <p className="text-xs text-slate-500">
                  Showing {(page - 1) * limit + 1} - {Math.min(page * limit, total)} of {total} active jobs
                </p>
                <div className="flex gap-2">
                  <Button variant="ghost" type="button" onClick={() => gotoPage(page - 1)} disabled={page <= 1}>
                    Prev
                  </Button>
                  <span className="inline-flex min-w-8 items-center justify-center rounded bg-slate-800 px-2 text-xs">{page}</span>
                  <Button
                    variant="ghost"
                    type="button"
                    onClick={() => gotoPage(page + 1)}
                    disabled={page >= pageCount}
                  >
                    Next
                  </Button>
                </div>
              </div>
            </div>
          ) : null}
        </CardContent>
      </Card>
    </div>
  );
}

function StatCard({ title, value, hint }: { title: string; value: string; hint: string }) {
  return (
    <Card>
      <CardContent className="py-3">
        <p className="text-xs tracking-wide text-slate-400">{title}</p>
        <p className="mt-1 text-2xl font-semibold text-emerald-300">{value}</p>
        <p className="mt-1 text-xs text-slate-500">{hint}</p>
      </CardContent>
    </Card>
  );
}

function timeAgo(input: string) {
  const value = new Date(input).getTime();
  if (!Number.isFinite(value)) {
    return "-";
  }

  const seconds = Math.floor((Date.now() - value) / 1000);
  if (seconds < 60) return `${seconds}s ago`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.floor(hours / 24);
  return `${days}d ago`;
}
