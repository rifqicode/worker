import { apiRequest } from "@/lib/api/client";
import type { Paginated, Queue } from "@/types/job";

export type QueueFilter = {
  status?: string;
  topic?: string;
  job_id?: string;
  runner?: string;
  page?: number;
  limit?: number;
};

export type RetryQueueInput = {
  topic?: string;
  job_id?: string;
  limit: number;
};

export type RetryQueueResult = {
  retried: number;
  skipped: number;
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

export function listQueues(filter: QueueFilter) {
  const query = toQueryString(filter);
  return apiRequest<Paginated<Queue>>(`/jobs/queues${query ? `?${query}` : ""}`);
}

export function getQueue(id: string) {
  return apiRequest<Queue>(`/jobs/queues/${id}`);
}

export function retryQueues(input: RetryQueueInput) {
  return apiRequest<RetryQueueResult>("/jobs/queues/retry", {
    method: "POST",
    body: input,
  });
}

export function retryQueueById(id: string) {
  return apiRequest<{ queue_id: string }>(`/jobs/queues/${id}/retry`, {
    method: "POST",
  });
}
