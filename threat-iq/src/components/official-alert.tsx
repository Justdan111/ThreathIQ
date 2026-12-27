import { ExternalLink } from "lucide-react";
import type { Agency, OfficialUpdate } from "@/lib/api";
import { fullDate, timeAgo } from "@/lib/labels";
import { cn } from "@/lib/utils";
import { SeverityMark } from "./severity";

export const inForce = (u: OfficialUpdate, now = Date.now()) => u.expiresAt !== null && new Date(u.expiresAt).getTime() > now;

export function OfficialAlert({ update: u, sources, children }: { update: OfficialUpdate; sources: Agency[]; children?: React.ReactNode }) {
  const active = inForce(u);
  const source = sources.find((s) => s.key === u.source);
  const warning = u.expiresAt !== null;
  return (
    <li id={u.id} className={cn("scroll-mt-24 rounded-2xl border bg-card p-5", warning && !active && "text-muted-foreground")}>
      <div className="flex gap-3">
        {warning && <><SeverityMark severity={u.severity} className={cn("mt-1 size-5", !active && "opacity-40")} /><span className="sr-only">{u.severity} severity.</span></>}
        <div className="min-w-0 flex-1">
          <h3 className="type-heading break-words">{u.title}</h3>
          <p className="mt-0.5 text-sm text-muted-foreground">{source?.name ?? u.source}{source && !source.automatic && ", posted by a ThreatIQ admin"}, <time dateTime={u.publishedAt} title={fullDate(u.publishedAt)}>{timeAgo(u.publishedAt)}</time></p>
          {warning && <p className={cn("mt-2 text-sm font-semibold", active && "text-foreground")}>{active ? "In force until" : "Ended"} {fullDate(u.expiresAt!)}</p>}
          <p className="mt-2 max-w-[70ch] break-words">{u.summary}</p>
          {u.instruction && <p className="mt-2 max-w-[70ch] break-words"><strong>What to do: </strong>{u.instruction}</p>}
          {u.area && <p className="mt-2 text-sm text-muted-foreground">Area: {u.area}</p>}
          <a href={u.url} target="_blank" rel="noopener noreferrer" className="mt-3 inline-flex items-center gap-1.5 text-sm font-semibold text-primary hover:underline">Read the original<ExternalLink className="size-3.5" aria-hidden /></a>
          {children}
        </div>
      </div>
    </li>
  );
}
