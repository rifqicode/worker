import { type FormEvent, useState } from "react";
import { Link } from "react-router-dom";
import { createJob } from "@/lib/api/jobs";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Button } from "@/components/ui/button";

type HttpMethod = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

export function CreateJobPage() {
  const [type, setType] = useState<"single" | "datasource">("single");
  const [priority, setPriority] = useState<"high" | "normal" | "low">("normal");
  const [runner, setRunner] = useState("email");
  const [topic, setTopic] = useState("");
  const [actionUrl, setActionUrl] = useState("https://example.com/internal/action");
  const [actionMethod, setActionMethod] = useState<HttpMethod>("POST");
  const [actionTimeout, setActionTimeout] = useState("30000");
  const [actionHeadersText, setActionHeadersText] = useState(JSON.stringify({ "X-Source": "dashboard" }, null, 2));
  const [singleDataText, setSingleDataText] = useState(JSON.stringify({ order_id: "A-001" }, null, 2));
  const [sourceUrl, setSourceUrl] = useState("https://example.com/api/items");
  const [sourceMethod, setSourceMethod] = useState<HttpMethod>("GET");
  const [sourceTimeout, setSourceTimeout] = useState("30000");
  const [sourceHeadersText, setSourceHeadersText] = useState(JSON.stringify({}, null, 2));
  const [sourceBodyText, setSourceBodyText] = useState(JSON.stringify({}, null, 2));
  const [resultId, setResultId] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  function parseJsonObject<T>(text: string, fieldName: string): T {
    const parsed = JSON.parse(text) as unknown;
    if (!parsed || Array.isArray(parsed) || typeof parsed !== "object") {
      throw new Error(`${fieldName} must be a JSON object`);
    }
    return parsed as T;
  }

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setResultId("");
    setLoading(true);

    try {
      const actionHeaders = parseJsonObject<Record<string, string>>(actionHeadersText, "Action headers");
      const actionTimeoutMS = Number(actionTimeout);

      if (!Number.isInteger(actionTimeoutMS) || actionTimeoutMS <= 0) {
        throw new Error("Action timeout must be a positive number");
      }

      const payload = {
        type,
        priority,
        runner,
        topic: topic.trim() || undefined,
        action: {
          url: actionUrl,
          method: actionMethod,
          headers: actionHeaders,
          timeout_ms: actionTimeoutMS,
        },
      } as {
        type: "single" | "datasource";
        priority: "high" | "normal" | "low";
        runner: string;
        topic?: string;
        action: {
          url: string;
          method: HttpMethod;
          headers: Record<string, string>;
          timeout_ms: number;
        };
        source?: {
          url: string;
          method: HttpMethod;
          headers: Record<string, string>;
          timeout_ms: number;
          body: Record<string, unknown>;
        };
        data?: unknown;
      };

      if (type === "single") {
        payload.data = JSON.parse(singleDataText) as unknown;
      }

      if (type === "datasource") {
        const sourceHeaders = parseJsonObject<Record<string, string>>(sourceHeadersText, "Source headers");
        const sourceBody = parseJsonObject<Record<string, unknown>>(sourceBodyText, "Source body");
        const sourceTimeoutMS = Number(sourceTimeout);

        if (!Number.isInteger(sourceTimeoutMS) || sourceTimeoutMS <= 0) {
          throw new Error("Source timeout must be a positive number");
        }

        payload.source = {
          url: sourceUrl,
          method: sourceMethod,
          headers: sourceHeaders,
          timeout_ms: sourceTimeoutMS,
          body: sourceBody,
        };
      }

      const result = await createJob({
        ...payload,
      });
      setResultId(result.job_id);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Create job failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="grid gap-4 xl:grid-cols-[1fr_320px]">
      <Card>
        <CardHeader>
          <p className="text-slate-300">Define the execution parameters for a new worker task.</p>
        </CardHeader>
        <CardContent>
          <form className="space-y-4" onSubmit={onSubmit}>
            <div className="grid gap-3 md:grid-cols-2">
              <div>
                <label className="mb-1 block text-xs tracking-widest text-slate-300">TYPE</label>
                <select value={type} onChange={(e) => setType(e.target.value as "single" | "datasource")} className="h-10 w-full rounded-lg border border-slate-700 bg-slate-950 px-3 text-sm">
                  <option value="single">Single Execution</option>
                  <option value="datasource">Datasource</option>
                </select>
              </div>
              <div>
                <label className="mb-1 block text-xs tracking-widest text-slate-300">PRIORITY</label>
                <select value={priority} onChange={(e) => setPriority(e.target.value as "high" | "normal" | "low")} className="h-10 w-full rounded-lg border border-slate-700 bg-slate-950 px-3 text-sm">
                  <option value="high">High</option>
                  <option value="normal">Normal</option>
                  <option value="low">Low</option>
                </select>
              </div>
              <div>
                <label className="mb-1 block text-xs tracking-widest text-slate-300">RUNNER</label>
                <Input value={runner} onChange={(e) => setRunner(e.target.value)} required placeholder="e.g. node-executor-v12" />
              </div>
              <div>
                <label className="mb-1 block text-xs tracking-widest text-slate-300">TOPIC (OPTIONAL)</label>
                <Input value={topic} onChange={(e) => setTopic(e.target.value)} placeholder="Worker message group..." />
              </div>
            </div>

            <div className="space-y-3 rounded-lg border border-slate-800 p-3">
              <p className="text-xs tracking-widest text-slate-300">ACTION CONFIG</p>
              <div className="grid gap-3 md:grid-cols-3">
                <div className="md:col-span-2">
                  <label className="mb-1 block text-xs text-slate-400">Action URL</label>
                  <Input value={actionUrl} onChange={(e) => setActionUrl(e.target.value)} type="url" required placeholder="https://service/action" />
                </div>
                <div>
                  <label className="mb-1 block text-xs text-slate-400">Action Method</label>
                  <select value={actionMethod} onChange={(e) => setActionMethod(e.target.value as HttpMethod)} className="h-10 w-full rounded-lg border border-slate-700 bg-slate-950 px-3 text-sm">
                    <option value="GET">GET</option>
                    <option value="POST">POST</option>
                    <option value="PUT">PUT</option>
                    <option value="PATCH">PATCH</option>
                    <option value="DELETE">DELETE</option>
                  </select>
                </div>
              </div>
              <div className="grid gap-3 md:grid-cols-2">
                <div>
                  <label className="mb-1 block text-xs text-slate-400">Action Timeout (ms)</label>
                  <Input value={actionTimeout} onChange={(e) => setActionTimeout(e.target.value)} type="number" min="1" max="120000" />
                </div>
              </div>
            </div>

            {type === "datasource" ? (
              <div className="space-y-3 rounded-lg border border-slate-800 p-3">
                <p className="text-xs tracking-widest text-slate-300">SOURCE CONFIG</p>
                <div className="grid gap-3 md:grid-cols-3">
                  <div className="md:col-span-2">
                    <label className="mb-1 block text-xs text-slate-400">Source URL</label>
                    <Input value={sourceUrl} onChange={(e) => setSourceUrl(e.target.value)} type="url" required={type === "datasource"} placeholder="https://source/api" />
                  </div>
                  <div>
                    <label className="mb-1 block text-xs text-slate-400">Source Method</label>
                    <select value={sourceMethod} onChange={(e) => setSourceMethod(e.target.value as HttpMethod)} className="h-10 w-full rounded-lg border border-slate-700 bg-slate-950 px-3 text-sm">
                      <option value="GET">GET</option>
                      <option value="POST">POST</option>
                      <option value="PUT">PUT</option>
                      <option value="PATCH">PATCH</option>
                      <option value="DELETE">DELETE</option>
                    </select>
                  </div>
                </div>
                <div>
                  <label className="mb-1 block text-xs text-slate-400">Source Timeout (ms)</label>
                  <Input value={sourceTimeout} onChange={(e) => setSourceTimeout(e.target.value)} type="number" min="1" max="120000" />
                </div>
              </div>
            ) : null}

            {error && <p className="text-sm text-rose-400">{error}</p>}
            {resultId && (
              <p className="text-sm text-emerald-300">
                Job created: <Link className="underline" to={`/jobs/${resultId}`}>{resultId}</Link>
              </p>
            )}

            <Button className="h-11 w-full" type="submit" disabled={loading}>
              {loading ? "Submitting..." : "Create Job"}
            </Button>
          </form>
        </CardContent>
      </Card>

      <div className="space-y-3">
        <Card>
          <CardHeader>
            <h3 className="text-xs tracking-widest text-slate-300">ACTION HEADERS (JSON OBJECT)</h3>
          </CardHeader>
          <CardContent>
            <Textarea className="min-h-36 font-mono text-xs" value={actionHeadersText} onChange={(e) => setActionHeadersText(e.target.value)} />
          </CardContent>
        </Card>

        {type === "single" ? (
          <Card>
            <CardHeader>
              <h3 className="text-xs tracking-widest text-slate-300">DATA (JSON)</h3>
            </CardHeader>
            <CardContent>
              <Textarea className="min-h-64 font-mono text-xs" value={singleDataText} onChange={(e) => setSingleDataText(e.target.value)} />
            </CardContent>
          </Card>
        ) : (
          <>
            <Card>
              <CardHeader>
                <h3 className="text-xs tracking-widest text-slate-300">SOURCE HEADERS (JSON OBJECT)</h3>
              </CardHeader>
              <CardContent>
                <Textarea className="min-h-36 font-mono text-xs" value={sourceHeadersText} onChange={(e) => setSourceHeadersText(e.target.value)} />
              </CardContent>
            </Card>
            <Card>
              <CardHeader>
                <h3 className="text-xs tracking-widest text-slate-300">SOURCE BODY (JSON OBJECT)</h3>
              </CardHeader>
              <CardContent>
                <Textarea className="min-h-56 font-mono text-xs" value={sourceBodyText} onChange={(e) => setSourceBodyText(e.target.value)} />
              </CardContent>
            </Card>
          </>
        )}

        <Card>
          <CardContent className="py-3 text-sm text-slate-300">
            Payload sekarang disesuaikan dengan endpoint: action wajib, source wajib saat type datasource, dan data wajib saat type single.
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
