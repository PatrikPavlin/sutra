import { AlertTriangle, RefreshCw } from "lucide-react";
import { Button } from "./ui/button";
import { Card, CardContent } from "./ui/card";
import { EmptyState } from "./ui/EmptyState";
import { getErrorMessage } from "@/services/errorMessage";

/** A load failure shown in place, with a retry button. */
export function ErrorCard({ title, error, onRetry }: { title: string; error: unknown; onRetry?: () => void }) {
  return (
    <Card>
      <CardContent className="pt-6">
        <EmptyState
          icon={<AlertTriangle />}
          title={title}
          description={getErrorMessage(error)}
          action={
            onRetry ? (
              <Button variant="outline" size="sm" onClick={onRetry}>
                <RefreshCw /> Retry
              </Button>
            ) : undefined
          }
        />
      </CardContent>
    </Card>
  );
}

/** A compact single-line notice for failed background refreshes while cached data stays visible. */
export function RefreshNotice({
  error,
  onRetry,
  message = "Refresh failed. Showing the last results.",
}: {
  error: unknown;
  onRetry?: () => void;
  message?: string;
}) {
  const detail = getErrorMessage(error);
  const title = detail ? `${message} (${detail})` : message;
  return (
    <div
      role="alert"
      title={title}
      className="flex min-w-0 items-center gap-2 rounded-md border border-warning/30 bg-warning/10 px-3 py-1.5 text-xs text-warning"
    >
      <AlertTriangle className="h-3.5 w-3.5 shrink-0" aria-hidden />
      <span className="min-w-0 flex-1 truncate">
        <span className="font-medium">{message}</span>
        {detail ? <span className="ml-1.5 opacity-80">{detail}</span> : null}
      </span>
      {onRetry && (
        <Button
          variant="ghost"
          size="xs"
          className="h-6 shrink-0 px-2 text-xs text-warning hover:bg-warning/15 hover:text-warning"
          onClick={onRetry}
        >
          <RefreshCw className="h-3 w-3" /> Retry
        </Button>
      )}
    </div>
  );
}
