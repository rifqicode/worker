import { apiRequest } from "@/lib/api/client";
import type { Job, Paginated, QueueSummary } from "@/types/job";

export type JobFilter = {
  status?: string;
  runner?: string;
  priority?: string;
  topic?: string;
  page?: number;
  limit?: number;
};

export type CreateJobInput = {
  type: "single" | "datasource";
  priority: "high" | "normal" | "low";
  runner: string;
  topic?: string;
  action: {
    url: string;
    method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
    headers?: Record<string, string>;
    timeout_ms?: number;
  };
  source?: {
    url: string;
    method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
    headers?: Record<string, string>;
    timeout_ms?: number;
    body?: Record<string, unknown>;
  };
  data?: unknown;
};

export type CreateJobResult = {
  job_id: string;
  status: string;
  resolved_topic?: string;
};

function toQueryString(filter: Record<string, string | number | undefined>) {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(filter)) {
    if (value !== undefined && value !== "") {
      params.set(key, String(value));
    }
  }
  return params.toString();
}

export function listJobs(filter: JobFilter) {
  const query = toQueryString(filter);
  return apiRequest<Paginated<Job>>(`/jobs${query ? `?${query}` : ""}`);
}

export function createJob(input: CreateJobInput) {
  return apiRequest<CreateJobResult>("/jobs", {
    method: "POST",
    body: input,
  });
}

export function getJob(id: string) {
  return apiRequest<{ job: Job; queue_summary: QueueSummary }>(`/jobs/${id}`);
}

export function retryJob(id: string, reason: string) {
  return apiRequest<CreateJobResult>(`/jobs/${id}/retry`, {
    method: "POST",
    body: { reason },
  });
}
