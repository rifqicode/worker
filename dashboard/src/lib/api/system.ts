import { env } from "@/lib/config/env";

export type SystemHealthSnapshot = {
  cpuUsage: number | null;
  memoryUsage: number | null;
  diskUsage: number | null;
};

function resolveRootBaseUrl() {
  return env.apiBaseUrl.replace(/\/api\/v1\/?$/, "");
}

function toPercentValue(value: unknown): number | null {
  if (typeof value === "number" && Number.isFinite(value)) {
    return Math.max(0, Math.min(100, value));
  }
  if (typeof value === "string") {
    const parsed = Number(value.replace("%", "").trim());
    if (Number.isFinite(parsed)) {
      return Math.max(0, Math.min(100, parsed));
    }
  }
  return null;
}

export async function getSystemHealthSnapshot(): Promise<SystemHealthSnapshot> {
  const rootBaseUrl = resolveRootBaseUrl();
  const response = await fetch(`${rootBaseUrl}/health`, {
    method: "GET",
    headers: {
      "Content-Type": "application/json",
    },
  });

  if (!response.ok) {
    throw new Error(`Health endpoint failed with status ${response.status}`);
  }

  const json = (await response.json()) as Record<string, unknown>;
  const metrics = (json.metrics as Record<string, unknown> | undefined) ?? json;

  return {
    cpuUsage: toPercentValue(metrics.cpu_usage ?? metrics.cpu ?? metrics.cpu_percent),
    memoryUsage: toPercentValue(metrics.mem_usage ?? metrics.memory_usage ?? metrics.memory ?? metrics.memory_percent),
    diskUsage: toPercentValue(metrics.disk_usage ?? metrics.disk ?? metrics.disk_percent),
  };
}