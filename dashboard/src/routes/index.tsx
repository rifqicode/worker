import { createBrowserRouter } from "react-router-dom";
import { ProtectedRoute } from "@/routes/protected-route";
import { AppShell } from "@/components/layout/app-shell";
import { LoginPage } from "@/pages/auth/login-page";
import { OverviewPage } from "@/pages/dashboard/overview-page";
import { JobsPage } from "@/pages/jobs/jobs-page";
import { CreateJobPage } from "@/pages/jobs/create-job-page";
import { JobDetailPage } from "@/pages/jobs/job-detail-page";
import { QueueDetailPage } from "@/pages/queues/queue-detail-page";
import { SettingsPage } from "@/pages/settings/settings-page";

export const router = createBrowserRouter([
  {
    path: "/login",
    element: <LoginPage />,
  },
  {
    path: "/",
    element: <ProtectedRoute />,
    children: [
      {
        path: "/",
        element: <AppShell />,
        children: [
          { index: true, element: <OverviewPage /> },
          { path: "jobs", element: <JobsPage /> },
          { path: "jobs/new", element: <CreateJobPage /> },
          { path: "jobs/:id", element: <JobDetailPage /> },
          { path: "queues/:id", element: <QueueDetailPage /> },
          { path: "settings", element: <SettingsPage /> },
        ],
      },
    ],
  },
]);
