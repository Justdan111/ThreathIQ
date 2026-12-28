import { cn } from "@/lib/utils";
import type { Severity, Status } from "@/lib/api";
import { severityLabel, statusLabel } from "@/lib/labels";
import { CheckCircle2, CircleDashed, Flag, ShieldCheck } from "lucide-react";

// Road-sign shapes, so severity reads without colour. The map draws the same paths.
export const severityPath: Record<Severity, string> = {
  critical: "M7.4 1h9.2L23 7.4v9.2L16.6 23H7.4L1 16.6V7.4z",
  high: "M12 1.5 23.5 22H.5z",
  medium: "M12 .5 23.5 12 12 23.5.5 12z",
  low: "M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20z",
};
const fill: Record<Severity, string> = { critical: "fill-critical", high: "fill-high", medium: "fill-medium", low: "fill-low" };

export function SeverityMark({ severity, className }: { severity: Severity; className?: string }) {
  return <svg viewBox="0 0 24 24" aria-hidden className={cn("size-4 shrink-0", fill[severity], className)}><path d={severityPath[severity]} /></svg>;
}

export function SeverityBadge({ severity }: { severity: Severity }) {
  return <span className="inline-flex items-center gap-1.5 text-sm font-semibold"><SeverityMark severity={severity} />{severityLabel[severity]}</span>;
}

const statusIcon = { pending: CircleDashed, verified: ShieldCheck, resolved: CheckCircle2, rejected: Flag };
export function StatusBadge({ status }: { status: Status }) {
  const Icon = statusIcon[status];
  return (
    <span className={cn("inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-semibold", status === "verified" || status === "resolved" ? "bg-success/12 text-success" : "bg-muted text-muted-foreground")}>
      <Icon className="size-3.5" aria-hidden />{statusLabel[status]}
    </span>
  );
}
