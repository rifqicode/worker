export type JobStatus =
  | "created"
  | "extracting"
  | "extract_failed"
  | "publishing"
  | "published"
  | "failed";

export type QueueStatus = "created" | "published" | "failed";

export type Priority = "high" | "normal" | "low";

export type Job = {
  id: string;
  type: "single" | "datasource";
  status: JobStatus;
  priority?: Priority;
  runner: string;
  topic?: string;
  source?: unknown;
  attempts?: number;
  max_attempts?: number;
  error_message?: string;
  created_by?: string;
  created_at: string;
  updated_at: string;
};

export type Queue = {
  id: string;
  job_id: string;
  status: QueueStatus;
  topic: string;
  priority: Priority;
  runner: string;
  data: unknown;
  result?: unknown;
  attempts: number;
  error_message?: string;
  published_at?: string;
  created_at: string;
  updated_at: string;
};

export type QueueSummary = {
  total: number;
  created: number;
  published: number;
  failed: number;
};

export type Paginated<T> = {
  items: T[];
  total: number;
};
