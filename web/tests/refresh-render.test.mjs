import test from "node:test";
import assert from "node:assert/strict";
import { build } from "esbuild";

const resolveDir = new URL("..", import.meta.url).pathname;
const banner = { js: `import { createRequire } from "node:module"; const require = createRequire(process.cwd() + "/package.json");` };
const stubExports = (list) =>
  `import React from "react"; ${list.map(name => `export const ${name} = p => React.createElement("div", { "data-stub": "${name}", "data-role": p.role }, p.title, p.message, p.children, p.actions);`).join("\n")}`;

// Render the actual Workers page with synthetic query states. This catches a
// background error replacing the table, including when the last list is empty.
const workersBuild = await build({
  stdin: {
    contents: `import React from "react"; import { renderToStaticMarkup } from "react-dom/server"; import WorkersPage from "./src/pages/WorkersPage.tsx"; export const render = () => renderToStaticMarkup(React.createElement(WorkersPage));`,
    resolveDir,
    loader: "tsx",
  },
  bundle: true, write: false, platform: "node", format: "esm", jsx: "automatic", banner,
  plugins: [{
    name: "synthetic-page-dependencies",
    setup(build) {
      build.onResolve({ filter: /^(lucide-react|react-router-dom|@\/)/ }, args => ({ path: args.path, namespace: "stub" }));
      build.onLoad({ filter: /.*/, namespace: "stub" }, args => {
        if (args.path.endsWith("/queues/hooks")) return { contents: "export const useWorkers = () => globalThis.__workersQuery;" };
        if (args.path.endsWith("/useClientPagination")) return { contents: "export const useClientPagination = rows => ({ pageItems: rows, resetPage() {}, setPage() {}, setPageSize() {} });" };
        if (args.path.endsWith("/useDocumentTitle")) return { contents: "export const useDocumentTitle = () => {};" };
        if (args.path.endsWith("/ErrorCard")) return { resolveDir, contents: `import React from "react"; export const ErrorCard = p => React.createElement("div", { "data-error-card": p.title }, p.title); export const RefreshNotice = p => React.createElement("div", { "data-refresh-notice": "1", role: "alert" }, p.message ?? "Refresh failed. Showing the last results.");` };
        const names = {
          "lucide-react": "Cpu RefreshCw", "react-router-dom": "Link",
          RelativeTime: "RelativeTime", button: "Button", card: "Card",
          DataPagination: "DataPagination", EmptyState: "EmptyState", FilterToolbar: "FilterToolbar",
          PageContainer: "PageContainer", PageHeader: "PageHeader", TableSkeleton: "TableSkeleton",
          table: "Table TableBody TableCell TableHead TableHeader TableRow",
        };
        const key = args.path.split("/").pop();
        const exports = names[args.path] ?? names[key];
        assert.ok(exports, `unexpected import ${args.path}`);
        return { resolveDir, contents: stubExports(exports.split(" ")) };
      });
    },
  }],
});
const { render: renderWorkers } = await import(`data:text/javascript;base64,${Buffer.from(workersBuild.outputFiles[0].text).toString("base64")}`);

// Render the actual ScheduleDetailPage, BulkOperationPage, and WorkflowDetailView
// with synthetic query states to verify 404 precedence and single-notice collapse.
const detailBuild = await build({
  stdin: {
    contents: `
      import React from "react";
      import { renderToStaticMarkup } from "react-dom/server";
      import ScheduleDetailPage from "./src/pages/ScheduleDetailPage.tsx";
      import BulkOperationPage from "./src/pages/BulkOperationPage.tsx";
      import { WorkflowDetailView } from "./src/feature/workflows/components/WorkflowDetailView.tsx";
      export { ApiError } from "./src/services/api.ts";
      export const renderSchedule = () => renderToStaticMarkup(React.createElement(ScheduleDetailPage));
      export const renderBulk = () => renderToStaticMarkup(React.createElement(BulkOperationPage));
      export const renderWorkflow = () => renderToStaticMarkup(React.createElement(WorkflowDetailView, { workflowId: "wf-1", runId: "run-1" }));
    `,
    resolveDir,
    loader: "tsx",
  },
  bundle: true, write: false, platform: "node", format: "esm", jsx: "automatic", banner,
  plugins: [{
    name: "synthetic-detail-dependencies",
    setup(build) {
      build.onResolve({ filter: /^(lucide-react|react-router-dom|@\/|\.\.?\/)/ }, args => {
        if (args.importer.includes("node_modules")) return null;
        if (args.path.includes("/services/api")) return { path: "api", namespace: "stub" };
        if (args.path.endsWith("/pages/ScheduleDetailPage.tsx") || args.path.endsWith("/pages/BulkOperationPage.tsx") || args.path.endsWith("/WorkflowDetailView.tsx")) return null;
        if (args.path.endsWith("/lib/utils")) return { path: "utils", namespace: "stub" };
        if (args.path.endsWith("/lib/format")) return { path: "format", namespace: "stub" };
        if (args.path === "../status" || args.path.endsWith("/workflows/status")) return { path: "wf-status", namespace: "stub" };
        if (args.path.endsWith("/workflows/search")) return { path: "wf-search", namespace: "stub" };
        if (args.path === "../paging" || args.path.endsWith("/workflows/paging")) return { path: "wf-paging", namespace: "stub" };
        if (args.path === "../diagnostics" || args.path.endsWith("/workflows/diagnostics")) return { path: "wf-diag", namespace: "stub" };
        if (args.path.endsWith("/schedules/labels")) return { path: "sched-labels", namespace: "stub" };
        if (args.path.endsWith("/bulk/labels")) return { path: "bulk-labels", namespace: "stub" };
        if (args.path.endsWith("/ErrorCard")) return { path: "error-card", namespace: "stub" };
        if (args.path.endsWith("/schedules/hooks")) return { path: "sched-hooks", namespace: "stub" };
        if (args.path.endsWith("/bulk/hooks")) return { path: "bulk-hooks", namespace: "stub" };
        if (args.path === "../hooks" || args.path.endsWith("/workflows/hooks")) return { path: "wf-hooks", namespace: "stub" };
        if (args.path.endsWith("/useDocumentTitle")) return { path: "doc-title", namespace: "stub" };
        if (args.path === "react-router-dom") return { path: "rrd", namespace: "stub" };
        if (args.path === "lucide-react") return { path: "icons", namespace: "stub" };
        return { path: args.path, namespace: "stub-generic" };
      });
      build.onLoad({ filter: /.*/, namespace: "stub" }, args => {
        const map = {
          api: `export class ApiError extends Error { constructor(status, body) { super(body?.message || ""); this.status = status; } }`,
          utils: `export const cn = (...a) => a.filter(Boolean).join(" ");`,
          format: `export const formatDateTime = () => ""; export const formatDuration = () => ""; export const formatNumber = n => String(n ?? 0); export const durationBetween = () => 0; export const isZeroDuration = () => true;`,
          "wf-status": `export const isOpen = s => s === "RUNNING"; export const isPayloadView = () => false; export const workflowLink = (w, r) => w + "/" + (r ?? "");`,
          "wf-search": `export const EMPTY_SEARCH = {}; export const describeFilter = () => []; export const toSearchParams = () => "";`,
          "wf-paging": `export const getWorkflowListReturn = () => undefined;`,
          "wf-diag": `export const deadlineNear = () => false;`,
          "sched-labels": `export const describeSpec = () => ({ when: "0 * * * *", tz: "UTC" }); export const overlapLabel = () => "Skip";`,
          "bulk-labels": `export const ACTION_LABEL = {}; export const BULK_STATUS = {}; export const ITEM_STATUS = {}; export const bulkDone = () => 0; export const bulkEta = () => null;`,
          "error-card": `import React from "react"; export const ErrorCard = p => React.createElement("div", { "data-error-card": p.title }, p.title); export const RefreshNotice = p => React.createElement("div", { "data-refresh-notice": "1", role: "alert" }, p.message ?? "Refresh failed. Showing the last results.");`,
          "sched-hooks": `export const useSchedule = () => globalThis.__scheduleQuery; export const useScheduleActions = () => ({ trigger: {}, pause: {}, remove: {} });`,
          "bulk-hooks": `export const useBulkOperation = () => globalThis.__bulkQuery; export const useBulkItems = () => globalThis.__bulkItemsQuery; export const useBulkActions = () => ({ cancel: {} });`,
          "wf-hooks": `
            export const useRun = () => globalThis.__wfQueries.run;
            export const useRunSummary = () => globalThis.__wfQueries.summary;
            export const useHistory = () => globalThis.__wfQueries.history;
            export const usePendingActivities = () => globalThis.__wfQueries.pending;
            export const useSignals = () => globalThis.__wfQueries.signals;
            export const useRunsOfWorkflow = () => globalThis.__wfQueries.runs;
            export const useChildren = () => globalThis.__wfQueries.children;
            export const useArchivedRuns = () => globalThis.__wfQueries.archived;
            export const useRunPayload = () => globalThis.__wfQueries.payload;
            export const useWorkflowActions = () => ({ retryTask: {}, cancel: {}, terminate: {} });
          `,
          "doc-title": `export const useDocumentTitle = () => {};`,
          rrd: `import React from "react"; export const Link = p => React.createElement("a", { href: p.to }, p.children); export const useNavigate = () => () => {}; export const useParams = () => ({ id: "target-id" }); export const useSearchParams = () => [new URLSearchParams(), () => {}]; export const useLocation = () => ({ state: null });`,
          icons: `import React from "react"; const I = () => null; export const History = I, Inbox = I, Pause = I, Pencil = I, Play = I, Trash2 = I, Zap = I, ArrowRight = I, RefreshCw = I, XCircle = I, Ban = I, GanttChart = I, List = I, Mail = I, OctagonX = I, RotateCcw = I, Waypoints = I;`,
        };
        return { resolveDir, contents: map[args.path] };
      });
      build.onLoad({ filter: /.*/, namespace: "stub-generic" }, () => ({
        resolveDir,
        contents: `import React from "react"; const C = p => React.createElement("div", null, p.pid, p.title, p.children, p.actions); export default C; export const Alert = C, AlertDescription = C, AlertTitle = C, Badge = C, Button = C, Card = C, CardContent = C, ConfirmDialog = C, DataPagination = C, DetailHeader = C, DetailPageSkeleton = C, EmptyState = C, ErrorBlock = C, Input = C, JsonView = C, Label = C, PageContainer = C, PagedList = C, ReasonDialog = C, RelativeTime = C, RunSummaryStrip = C, RunsTable = C, RunStatusCell = C, SectionCard = C, Segmented = C, SignalDialog = C, SignalsTable = C, Skeleton = C, Stat = C, StepThread = C, EventHistory = C, PendingActivities = C, TableSkeleton = C, Tabs = C, TabsContent = C, TabsList = C, TabsTrigger = C, TimeAxis = C, WaitingOnPanel = C, ArchivedRunsTable = C, BackfillDialog = C, BackfillsList = C, BulkProgress = C;`,
      }));
    },
  }],
});
const { ApiError, renderSchedule, renderBulk, renderWorkflow } = await import(`data:text/javascript;base64,${Buffer.from(detailBuild.outputFiles[0].text).toString("base64")}`);
const query = overrides => ({ data: undefined, isError: false, isLoading: false, isFetching: false, dataUpdatedAt: 0, refetch() {}, ...overrides });

test("workers retain cached rows and show a retry notice after refresh fails", () => {
  globalThis.__workersQuery = query({ data: [{ worker: "synthetic-worker", queue: "example", workflow_tasks: 1, activity_tasks: 0 }] });
  assert.match(renderWorkers(), /synthetic-worker/);
  globalThis.__workersQuery = query({ ...globalThis.__workersQuery, isError: true, error: new Error("offline") });
  const stale = renderWorkers();
  assert.match(stale, /synthetic-worker/);
  assert.match(stale, /data-refresh-notice="1"/);
  assert.doesNotMatch(stale, /Workers couldn’t be loaded/);
  globalThis.__workersQuery = query({ data: [], isError: true, error: new Error("offline") });
  assert.match(renderWorkers(), /data-refresh-notice="1"/);
});

test("workers show the full error on a first-load failure", () => {
  globalThis.__workersQuery = query({ isError: true, error: new Error("offline") });
  const html = renderWorkers();
  assert.match(html, /Workers couldn’t be loaded/);
  assert.doesNotMatch(html, /data-refresh-notice/);
});

test("schedule detail shows not found on 404 even with cached data", () => {
  const cached = { id: "daily-cleanup", paused: false, spec: { cron: "0 * * * *" }, action: { workflow_type: "Cleanup", queue: "default", tags: {} }, upcoming_fires: [], recent_runs: [] };
  globalThis.__scheduleQuery = query({ data: cached, isError: true, error: new ApiError(404, { message: "not found" }) });
  const deleted = renderSchedule();
  assert.match(deleted, /Schedule not found/);
  assert.doesNotMatch(deleted, /Trigger now/);

  globalThis.__scheduleQuery = query({ data: cached, isError: true, error: new ApiError(503, { message: "offline" }) });
  const stale = renderSchedule();
  assert.match(stale, /daily-cleanup/);
  assert.match(stale, /data-refresh-notice="1"/);
});

test("bulk operation page shows not found on 404 even with cached data", () => {
  const cached = { id: "bulk-1", status: "RUNNING", action: "cancel", total: 2, succeeded: 0, skipped: 0, failed: 0, pending: 2, reason: "test", rate: 10, max_runs: 100, created_by: "op", request_id: "req-1" };
  globalThis.__bulkItemsQuery = query({ data: { items: [] } });
  globalThis.__bulkQuery = query({ data: cached, isError: true, error: new ApiError(404, { message: "not found" }) });
  const deleted = renderBulk();
  assert.match(deleted, /Bulk operation not found/);
  assert.doesNotMatch(deleted, /Cancel operation/);

  globalThis.__bulkQuery = query({ data: cached, isError: true, error: new ApiError(503, { message: "offline" }) });
  const stale = renderBulk();
  assert.match(stale, /bulk-1/);
  assert.match(stale, /data-refresh-notice="1"/);
});

test("workflow detail renders only one compact refresh notice when multiple queries fail", () => {
  const err = new Error("offline");
  globalThis.__wfQueries = {
    run: query({ data: { workflow_id: "wf-1", run_id: "run-1", workflow_type: "Demo", queue: "default", status: "RUNNING", task_count: 1 }, isError: true, error: err }),
    summary: query({ data: { pending_activities: [], blockers: [], event_count: 2 }, isError: true, error: err }),
    history: query({ data: { steps: [{ seq: 1, kind: "activity", name: "work", status: "STARTED" }] }, isError: true, error: err }),
    pending: query({ data: [], isError: true, error: err }),
    signals: query({ data: [], isError: true, error: err }),
    runs: query({ data: [], isError: true, error: err }),
    children: query({ data: [], isError: true, error: err }),
    archived: query({ data: [], isError: true, error: err }),
    payload: query({ data: undefined }),
  };
  const html = renderWorkflow();
  const notices = html.match(/data-refresh-notice="1"/g) ?? [];
  assert.equal(notices.length, 1);
  assert.match(html, /wf-1/);
});
