# Worker Controller Dashboard Plan

## 1) Goal
Build a web dashboard for `worker-controller` so operators can:
- authenticate and keep sessions active,
- create jobs (`single` and `datasource`),
- monitor jobs and queues,
- inspect details and failures,
- retry failed jobs and queue messages.

This plan is based on the currently implemented backend API flow in `worker-controller`.

## 2) Backend Flow Summary (Confirmed)

### Auth flow
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `GET /api/v1/auth/me`

Response envelope is consistent:
```json
{
  "success": true,
  "message": "...",
  "data": { "...": "..." }
}
```
Or on error:
```json
{
  "success": false,
  "error": "..."
}
```

`login/register/refresh` return `data.access_token`, which must be sent as:
`Authorization: Bearer <token>`.

### Job flow
- `POST /api/v1/jobs` creates job.
  - `single` job: queue is created and publish runs immediately.
  - `datasource` job: returns accepted quickly, then extraction/publish runs in background.
- `GET /api/v1/jobs` supports filters and pagination.
- `GET /api/v1/jobs/:id` returns job and queue summary.
- `POST /api/v1/jobs/:id/retry` retries failed/retryable job.

### Queue flow
- `GET /api/v1/jobs/queues` supports filters and pagination.
- `GET /api/v1/jobs/queues/:id` returns queue details.
- `POST /api/v1/jobs/queues/retry` bulk retry failed queues.

### Important statuses for UI
- Job status: `created`, `extracting`, `publishing`, `published`, `extract_failed`, `failed`
- Queue status: `pending`, `published`, `failed`
- Priority: `high`, `normal`, `low`

## 3) Stack Decision
Use **React + Vite + Tailwind CSS + shadcn/ui**.

Final stack for implementation:
- React 19 + TypeScript
- Vite (build/dev)
- React Router (routing)
- TanStack Query (server state)
- Tailwind CSS
- shadcn/ui

Architecture rule:
- No frontend server/BFF/proxy.
- The dashboard calls `worker-controller` endpoints directly from the browser.

## 4) Dashboard Information Architecture

### Public route
- `/login`

### Protected routes
- `/` -> Overview dashboard
- `/jobs` -> Jobs table with filters
- `/jobs/new` -> Create job form
- `/jobs/:id` -> Job details + queue summary + retry action
- `/queues` -> Queues table with filters
- `/queues/:id` -> Queue details
- `/settings` -> API base URL, token/session debug, environment info

## 5) Feature Breakdown

### A. Authentication module
- Login form (email/password) using `POST /auth/login`.
- Store access token client-side (memory + optional localStorage) and send via `Authorization` header.
- On app boot, call `GET /auth/me` to validate session.
- Add logout action calling `POST /auth/logout`.
- Optional token refresh interceptor using `POST /auth/refresh` on 401.

### B. Overview dashboard
- KPI cards:
  - total jobs (current filter window),
  - jobs by status,
  - total queues,
  - failed queues,
  - publish success rate.
- Trend chart (derived client-side from paginated fetch windows at first version).
- "Recent failures" list linking to job/queue detail pages.

### C. Jobs list page
- Server-driven table fields:
  - `id`, `type`, `status`, `priority`, `runner`, `topic`, `attempts`, `created_by`, `created_at`.
- Filters: status, runner, priority, topic, from/to datetime.
- Pagination with page + limit.
- Row click opens `/jobs/:id`.

### D. Create job page
- Form sections:
  - Job metadata: type, priority, runner, topic override, auto retry.
  - Data payload JSON editor.
- Preset modes:
  - `single`: object payload validation.
  - `datasource`: helper fields (endpoint, method, headers, paginate_key, data_key) then transform to `data` object.
- Submit to `POST /jobs`.
- Success path:
  - show returned `job_id`,
  - deep-link to detail page,
  - toast notification.

### E. Job detail page
- Fetch by `GET /jobs/:id`.
- Show full job metadata, payload preview, error message (if any).
- Show queue summary cards: total, pending, published, failed.
- Retry action button for retryable statuses -> `POST /jobs/:id/retry`.
- Link to filtered queue list for this job.

### F. Queues list page
- Server-driven table fields:
  - `id`, `job_id`, `status`, `topic`, `priority`, `runner`, `attempts`, `published_at`, `created_at`.
- Filters: status, topic, job_id, runner.
- Bulk retry panel:
  - topic/job_id inputs,
  - limit,
  - submit to `POST /jobs/queues/retry`,
  - show `retried` and `skipped` results.

### G. Queue detail page
- Fetch by `GET /jobs/queues/:id`.
- Show payload JSON and error details.
- Provide quick navigation to parent job.

## 6) Frontend Architecture

### Suggested project structure
```
dashboard/
  src/
    main.tsx
    App.tsx
    routes/
      index.tsx
      protected-route.tsx
    pages/
      auth/
        login-page.tsx
      dashboard/
        overview-page.tsx
      jobs/
        jobs-page.tsx
        create-job-page.tsx
        job-detail-page.tsx
      queues/
        queues-page.tsx
        queue-detail-page.tsx
      settings/
        settings-page.tsx
    layouts/
      app-layout.tsx
    components/
      layout/
      jobs/
      queues/
      dashboard/
      shared/
      ui/ (shadcn generated)
    lib/
      config/
        env.ts
      api/client.ts
      api/auth.ts
      api/jobs.ts
      api/queues.ts
      auth/session.ts
      utils/
      validators/
    types/
      api.ts
      job.ts
      queue.ts
      auth.ts
```

Environment contract:
- `VITE_API_BASE_URL=http://localhost:8080/api/v1`
- API client composes paths against `VITE_API_BASE_URL` and does direct `fetch`/`axios` requests.

### State and data fetching
- Use TanStack Query for server state + caching.
- Keep filters in URL query params for shareable views.
- Use optimistic UX only for retry actions where safe.

### UI framework usage
- Tailwind for utility styling.
- shadcn/ui for core components (table, form, dialog, toast, badge, tabs, sheet, command).
- Use status badges with strict color mapping:
  - success: published
  - warning: extracting/publishing/pending
  - destructive: failed/extract_failed

## 7) API Contract Mapping (UI -> backend)

### Auth
- Login form submit -> `POST /auth/login`
- Boot session check -> `GET /auth/me`
- Logout button -> `POST /auth/logout`
- Auto-refresh handler -> `POST /auth/refresh` (optional first release)
- All requests are direct browser requests to `worker-controller` base URL.

### Jobs
- Jobs table query -> `GET /jobs` with query params
- Create job submit -> `POST /jobs`
- Job detail -> `GET /jobs/:id`
- Retry job button -> `POST /jobs/:id/retry`

### Queues
- Queues table query -> `GET /jobs/queues`
- Queue detail -> `GET /jobs/queues/:id`
- Retry failed queues action -> `POST /jobs/queues/retry`

## 8) Validation and Error Handling
- Validate create-job form with Zod.
- Validate JSON payload before send.
- Normalize backend envelope errors (`error`) into user-friendly toasts.
- Handle 401 globally by redirecting to login and clearing stale token.
- Display inline empty states for zero results and dedicated error states for request failures.
- If API is unreachable/CORS-blocked, show dedicated connectivity error with base URL info.

## 9) CORS and Security Notes (Direct API)
- `worker-controller` must allow dashboard origin in CORS settings.
- Frontend should never embed secrets; only user access tokens are used.
- Keep token handling centralized in one client module.
- If localStorage is used, document XSS risk and prefer short TTL + refresh flow.

## 10) Delivery Plan (Phased)

### Phase 1 - Foundation
- Initialize React + Vite + Tailwind + shadcn/ui.
- Setup React Router route tree, app layout, navigation shell, and theme tokens.
- Build direct API client (`VITE_API_BASE_URL`) with auth header injection.
- Implement login/logout + protected routing.

### Phase 2 - Core CRUD monitoring
- Jobs list + filters + pagination.
- Job detail + queue summary.
- Queues list + queue detail.

### Phase 3 - Job operations
- Create job form (single + datasource modes).
- Retry job action.
- Bulk queue retry action.

### Phase 4 - Observability UX
- Overview KPIs and trends.
- Failure-focused widgets.
- Better loading/skeleton states and UX polish.

### Phase 5 - Hardening
- End-to-end smoke tests for auth + jobs + queues flows.
- Form and contract validation tests.
- Production env documentation.

## 11) Risks and Mitigations
- Token lifecycle edge cases:
  - Mitigation: central API client + clear refresh/redirect policy.
- Datasource jobs are async and may appear delayed:
  - Mitigation: polling/refresh controls and clear status legend.
- No dedicated aggregate endpoint for dashboard KPIs:
  - Mitigation: derive metrics from list endpoints first; add backend aggregate endpoint later if needed.
- Browser-to-API CORS mismatch:
  - Mitigation: verify allowed origins in `worker-controller` before dashboard rollout.

## 12) Definition of Done
- Operator can login and stay authenticated.
- Operator can create both job types from UI.
- Operator can view and filter jobs/queues.
- Operator can inspect individual job/queue payload and errors.
- Operator can retry failed job and failed queues.
- UI handles loading, empty, and error states cleanly.
- Basic tests pass and dashboard runs against local `worker-controller` API.