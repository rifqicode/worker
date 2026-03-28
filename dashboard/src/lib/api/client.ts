import { env } from "@/lib/config/env";
import { clearAccessToken, getAccessToken } from "@/lib/auth/session";
import type { ApiResponse } from "@/types/api";

type HttpMethod = "GET" | "POST" | "PUT" | "DELETE";

type RequestConfig = {
  method?: HttpMethod;
  body?: unknown;
  auth?: boolean;
};

export class ApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

export async function apiRequest<T>(path: string, config: RequestConfig = {}): Promise<T> {
  if (!env.apiBaseUrl) {
    throw new ApiError("Missing VITE_API_BASE_URL", 0);
  }

  const headers: Record<string, string> = {
    "Content-Type": "application/json",
  };

  if (config.auth !== false) {
    const token = getAccessToken();
    if (token) {
      headers.Authorization = `Bearer ${token}`;
    }
  }

  const response = await fetch(`${env.apiBaseUrl}${path}`, {
    method: config.method ?? "GET",
    headers,
    body: config.body ? JSON.stringify(config.body) : undefined,
  });

  const json = (await response.json()) as ApiResponse<T>;

  if (!response.ok || !json.success) {
    if (response.status === 401) {
      clearAccessToken();
    }
    const message = "error" in json ? json.error : `Request failed with status ${response.status}`;
    throw new ApiError(message, response.status);
  }

  return json.data;
}
