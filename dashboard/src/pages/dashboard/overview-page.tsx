import { useQuery } from "@tanstack/react-query";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { listQueues } from "@/lib/api/queues";
import { getSystemHealthSnapshot } from "@/lib/api/system";

export function OverviewPage() {
  const queueSummaryQuery = useQuery({
    queryKey: ["overview-queues-last-24h"],
    queryFn: getQueueSummaryLast24Hours,
    refetchInterval: 5000,
  });

  const systemHealthQuery = useQuery({
    queryKey: ["overview-system-health"],
    queryFn: getSystemHealthSnapshot,
    refetchInterval: 5000,
  });

  const queueSummary = queueSummaryQuery.data ?? {
    publishedLast24h: 0,
    successLast24h: 0,
    failedLast24h: 0,
  };

  const systemHealth = systemHealthQuery.data ?? {
    cpuUsage: null,
    memoryUsage: null,
    diskUsage: null,
  };

  return (
    <div className="space-y-5">
      <div>
        <p className="text-lg text-slate-300">Dashboard metrics are fetched from API endpoints and refreshed every 5 seconds.</p>
      </div>

      <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
        <MetricCard title="Published Queue" value={String(queueSummary.publishedLast24h)} subtitle="Last 24 hours" />
        <MetricCard title="Success Queue" value={String(queueSummary.successLast24h)} subtitle="Last 24 hours" />
        <MetricCard title="Failed Queue" value={String(queueSummary.failedLast24h)} subtitle="Last 24 hours" />
      </div>

      <div className="space-y-3">
        <h3 className="text-3xl font-semibold tracking-tight">System Health</h3>
        <Card>
          <CardContent className="space-y-3 py-4">
            <MetricLine label="CPU" value={toPercentLabel(systemHealth.cpuUsage)} bar={systemHealth.cpuUsage} />
            <MetricLine label="Memory" value={toPercentLabel(systemHealth.memoryUsage)} bar={systemHealth.memoryUsage} />
            <MetricLine label="Disk Usage" value={toPercentLabel(systemHealth.diskUsage)} bar={systemHealth.diskUsage} />
          </CardContent>
        </Card>
      </div>

      <div className="space-y-3">
        <h3 className="text-3xl font-semibold tracking-tight">Active Runners</h3>
        <Card>
          <CardContent className="py-6 text-center text-slate-400">
            No active runners data for now.
          </CardContent>
        </Card>
      </div>

      {queueSummaryQuery.isLoading || systemHealthQuery.isLoading ? <p className="text-slate-400">Loading metrics...</p> : null}
      {queueSummaryQuery.error ? <p className="text-rose-400">Queue metrics error: {(queueSummaryQuery.error as Error).message}</p> : null}
      {systemHealthQuery.error ? <p className="text-rose-400">System health error: {(systemHealthQuery.error as Error).message}</p> : null}
      <p className="text-xs text-slate-500">Auto refresh: every 5 seconds</p>
    </div>
  );
}

type Last24HoursQueueSummary = {
  publishedLast24h: number;
  successLast24h: number;
  failedLast24h: number;
};

async function getQueueSummaryLast24Hours(): Promise<Last24HoursQueueSummary> {
  const nowMs = Date.now();
  const cutoffMs = nowMs - 24 * 60 * 60 * 1000;
  const limit = 200;
  const maxPages = 20;

  let page = 1;
  let publishedLast24h = 0;
  let successLast24h = 0;
  let failedLast24h = 0;

  while (page <= maxPages) {
    const response = await listQueues({ page, limit });
    if (response.items.length === 0) {
      break;
    }

    let hitOlderThan24h = false;

    for (const queue of response.items) {
      const createdAtMs = new Date(queue.created_at).getTime();
      if (!Number.isFinite(createdAtMs) || createdAtMs < cutoffMs) {
        hitOlderThan24h = true;
        continue;
      }

      if (queue.status === "published") {
        publishedLast24h += 1;
        successLast24h += 1;
      }
      if (queue.status === "failed") {
        failedLast24h += 1;
      }
    }

    if (response.items.length < limit || hitOlderThan24h) {
      break;
    }

    page += 1;
  }

  return {
    publishedLast24h,
    successLast24h,
    failedLast24h,
  };
}

function toPercentLabel(value: number | null): string {
  if (value === null) {
    return "N/A";
  }
  return `${Math.round(value)}%`;
}

function MetricCard({ title, value, subtitle }: { title: string; value: string; subtitle: string }) {
  return (
    <Card>
      <CardHeader className="py-2">
        <p className="text-xs text-slate-400">{title}</p>
      </CardHeader>
      <CardContent className="py-3">
        <p className="text-4xl font-semibold leading-none text-sky-300">{value}</p>
        <p className="mt-2 text-xs text-slate-500">{subtitle}</p>
      </CardContent>
    </Card>
  );
}

function MetricLine({ label, value, bar }: { label: string; value: string; bar: number | null }) {
  const width = bar === null ? 0 : Math.max(0, Math.min(100, bar));
  return (
    <div>
      <div className="mb-1 flex items-center justify-between text-sm">
        <span className="text-slate-300">{label}</span>
        <strong>{value}</strong>
      </div>
      <div className="h-2 rounded bg-slate-900">
        <div className="h-2 rounded bg-emerald-300" style={{ width: `${width}%` }} />
      </div>
    </div>
  );
}
