import { Link } from "react-router-dom";
import { ChevronRight } from "lucide-react";
import { Checkbox } from "@/components/ui/checkbox";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { RelativeTime } from "@/components/RelativeTime";
import { useNow } from "@/hooks/useNow";
import { durationBetween, formatDateTime, formatDuration } from "@/lib/format";
import { cn } from "@/lib/utils";
import type { Run } from "@/types/sutra.types";
import { workflowLink } from "../status";
import type { WorkflowPaging } from "../paging";
import { RunStatusCell } from "./RunStatusBadge";

const MAX_TAGS = 3;
// Fixed columns keep their width, the others share the rest of the table.
const WIDTH = {
  select: "w-[3.375rem]",
  status: "w-[10.25rem]",
  id: "w-[21%]",
  type: "w-[11%]",
  queue: "w-[8%]",
  time: "w-[7.75rem]",
  duration: "w-[6.75rem]",
  open: "w-[2.375rem]",
};
const HEAD = "h-auto px-1.5 py-2 font-medium tracking-wide";
const CELL = "whitespace-normal px-1.5 py-2";

/**
 * Search results: a wide, desktop-first table. With `selection` each row gets
 * a checkbox (for bulk actions); the header box picks the whole page.
 */
export function SearchRunsTable({
  runs,
  selected,
  onToggle,
  onTogglePage,
  selectable,
  dimmed,
  returnTo,
  returnPaging,
}: {
  runs: Run[];
  selected: Set<string>;
  onToggle: (run: Run) => void;
  onTogglePage: (all: boolean) => void;
  selectable: boolean;
  dimmed?: boolean;
  returnTo: string;
  returnPaging: WorkflowPaging;
}) {
  const now = useNow(5_000);
  const pageAll = runs.length > 0 && runs.every((r) => selected.has(r.run_id));
  const pageSome = runs.some((r) => selected.has(r.run_id));
  return (
    <Table className="min-w-[84rem] table-fixed text-xs">
      <TableHeader className="bg-muted/40">
        <TableRow className="hover:bg-transparent">
          {selectable && (
            <TableHead className={cn(HEAD, "pl-4", WIDTH.select)}>
              <Checkbox
                aria-label="Select all runs on this page"
                checked={pageAll ? true : pageSome ? "indeterminate" : false}
                onCheckedChange={(c) => onTogglePage(c === true)}
              />
            </TableHead>
          )}
          <TableHead className={cn(HEAD, WIDTH.status, !selectable && "w-[10.875rem] pl-4")}>Status</TableHead>
          <TableHead className={cn(HEAD, WIDTH.id)}>Workflow ID · run</TableHead>
          <TableHead className={cn(HEAD, WIDTH.type)}>Type</TableHead>
          <TableHead className={cn(HEAD, WIDTH.queue)}>Queue</TableHead>
          <TableHead className={cn(HEAD, WIDTH.time)}>Started</TableHead>
          <TableHead className={cn(HEAD, WIDTH.time)}>Closed</TableHead>
          <TableHead className={cn(HEAD, WIDTH.duration, "text-right")}>Duration</TableHead>
          <TableHead className={HEAD}>Tags</TableHead>
          <TableHead className={cn(HEAD, WIDTH.open, "pr-4")}>
            <span className="sr-only">Open</span>
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody className={cn("transition-opacity", dimmed && "opacity-60")}>
        {runs.map((r) => {
          const on = selected.has(r.run_id);
          const tags = Object.entries(r.tags ?? {});
          const to = workflowLink(r.workflow_id, r.run_id);
          const state = { workflowListReturn: { to: returnTo, paging: returnPaging } };
          return (
            <TableRow
              key={r.run_id}
              aria-selected={selectable ? on : undefined}
              className={cn("hover:bg-accent/40", on && "bg-primary/[0.06]")}
            >
              {selectable && (
                <TableCell className={cn(CELL, "pl-4")}>
                  <Checkbox aria-label={`Select ${r.workflow_id}`} checked={on} onCheckedChange={() => onToggle(r)} />
                </TableCell>
              )}
              <TableCell className={cn(CELL, !selectable && "pl-4")}>
                <RunStatusCell status={r.status} blocked={r.blocked} />
              </TableCell>
              <TableCell className={CELL}>
                <Link to={to} state={state} className="block truncate font-mono text-[13px] font-medium hover:underline" title={r.workflow_id}>
                  {r.workflow_id}
                </Link>
                <span className="block truncate font-mono text-[11px] text-muted-foreground" title={r.run_id}>
                  {r.run_id}
                </span>
              </TableCell>
              <TableCell className={cn(CELL, "truncate")} title={r.workflow_type}>
                {r.workflow_type}
              </TableCell>
              <TableCell className={cn(CELL, "truncate font-mono text-muted-foreground")} title={r.queue}>
                {r.queue}
              </TableCell>
              <TableCell className={CELL} title={formatDateTime(r.created_at)}>
                <RelativeTime value={r.created_at} />
              </TableCell>
              <TableCell className={CELL} title={formatDateTime(r.closed_at)}>
                <RelativeTime value={r.closed_at} empty="Still open" />
              </TableCell>
              <TableCell className={cn(CELL, "text-right tabular-nums")}>
                {formatDuration(durationBetween(r.created_at, r.closed_at, now))}
              </TableCell>
              <TableCell className={CELL}>
                <div className="flex min-w-0 flex-wrap gap-1">
                  {tags.slice(0, MAX_TAGS).map(([k, v]) => {
                    const text = `${k}=${typeof v === "string" ? v : JSON.stringify(v)}`;
                    return (
                      <span key={k} className="max-w-[14rem] truncate rounded bg-muted px-1.5 py-0.5 font-mono text-[11px]" title={text}>
                        {text}
                      </span>
                    );
                  })}
                  {tags.length > MAX_TAGS && (
                    <span className="rounded px-1 py-0.5 text-[11px] text-muted-foreground" title={tags.slice(MAX_TAGS).map(([k]) => k).join(", ")}>
                      +{tags.length - MAX_TAGS}
                    </span>
                  )}
                </div>
              </TableCell>
              <TableCell className={cn(CELL, "pr-4")}>
                <Link to={to} state={state} aria-label={`Open ${r.workflow_id}`} className="block text-muted-foreground hover:text-foreground">
                  <ChevronRight className="h-4 w-4" />
                </Link>
              </TableCell>
            </TableRow>
          );
        })}
      </TableBody>
    </Table>
  );
}
