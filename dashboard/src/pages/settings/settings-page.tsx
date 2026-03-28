import { env } from "@/lib/config/env";
import { Card, CardContent, CardHeader } from "@/components/ui/card";

export function SettingsPage() {
  return (
    <Card>
      <CardHeader>
        <h1 className="text-lg font-semibold text-slate-100">Settings</h1>
      </CardHeader>
      <CardContent className="space-y-3 text-sm text-slate-300">
        <p>Frontend mode: Direct browser calls to worker-controller (no proxy server).</p>
        <div>
          <p className="text-slate-400">VITE_API_BASE_URL</p>
          <p className="rounded-md border border-slate-800 bg-slate-950 px-3 py-2 font-mono text-xs text-sky-300">
            {env.apiBaseUrl || "(not set)"}
          </p>
        </div>
        <p className="text-xs text-slate-500">
          If requests fail with CORS, allow this dashboard origin in worker-controller CORS middleware.
        </p>
      </CardContent>
    </Card>
  );
}
