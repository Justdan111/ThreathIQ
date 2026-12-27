"use client";

import { MapPin } from "lucide-react";
import Link from "next/link";
import { use } from "react";
import { Meter, Notice, Panel, QueryState } from "@/components/common";
import { LazyMap } from "@/components/map-lazy";
import { SeverityBadge, StatusBadge } from "@/components/severity";
import type { Incident, User } from "@/lib/api";
import { categoryLabel, fullDate, plural, timeAgo } from "@/lib/labels";
import { useIncident, useMe } from "@/lib/queries";

export default function IncidentPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const query = useIncident(id);
  const me = useMe().data;
  return (
    <>
      <Link href="/threat" className="mb-4 inline-block text-sm font-semibold text-primary hover:underline">All incidents</Link>
      <QueryState query={query} rows={5}>{query.data && me && <Detail incident={query.data} me={me} />}</QueryState>
    </>
  );
}

function Detail({ incident: i, me }: { incident: Incident; me: User }) {
  const admin = me.role === "admin";
  const reporter = i.mine ? "you" : i.reportedBy ? i.reportedBy.name : i.anonymous ? "someone who chose to stay anonymous" : "a former member";
  return (
    <div className="grid items-start gap-6 lg:grid-cols-[1fr_20rem]">
      <article className="min-w-0 space-y-6">
        <header>
          <div className="mb-3 flex flex-wrap items-center gap-3"><SeverityBadge severity={i.severity} /><StatusBadge status={i.status} /></div>
          <h1 className="type-title">{i.title}</h1>
          <p className="mt-2 text-muted-foreground">{categoryLabel[i.category]}, reported <time dateTime={i.createdAt} title={fullDate(i.createdAt)}>{timeAgo(i.createdAt)}</time> by {reporter}{admin && i.anonymous && !i.mine && i.reportedBy && " (hidden from other users)"}</p>
        </header>
        {i.status === "rejected" && <Notice tone="error">Rejected by an admin{i.reviewNote && `: ${i.reviewNote}`}</Notice>}
        {i.status === "pending" && <Notice>No admin has checked this yet. Treat it as a warning, not a fact.</Notice>}
        <p className="max-w-[70ch] whitespace-pre-wrap break-words leading-relaxed">{i.description}</p>
        {!!i.evidence?.length && (
          <ul aria-label="Photos" className="grid grid-cols-2 gap-3 sm:grid-cols-3">
            {i.evidence.map((e, n) => (
              <li key={e.id}><a href={`/api/v1/evidence/${e.id}`} target="_blank" className="press block overflow-hidden rounded-xl border">
                {/* Private images need the session cookie, which the Next image optimizer doesn't send. */}
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img src={`/api/v1/evidence/${e.id}`} alt={`Photo ${n + 1} from the report`} width={e.width} height={e.height} loading="lazy" className="aspect-4/3 w-full object-cover" />
              </a></li>
            ))}
          </ul>
        )}
      </article>

      <aside className="space-y-4 lg:sticky lg:top-20">
        <Panel title="How well supported">
          <div className="mb-2 flex items-baseline justify-between"><span className="text-3xl font-bold tracking-tight">{i.confidence}%</span><span className="text-sm text-muted-foreground">{plural(i.confirmations, "confirmation")}{i.flags > 0 && `, ${plural(i.flags, "doubt")}`}</span></div>
          <Meter value={i.confidence} label="Support for this report" />
          <p className="mt-3 text-sm text-muted-foreground">Based on detail, location, photos, confirmations and the reporter&apos;s record. It isn&apos;t proof.</p>
        </Panel>
        <Panel title="Where">
          <p className="flex gap-2"><MapPin className="mt-0.5 size-4.5 shrink-0 text-muted-foreground" aria-hidden />{i.location}</p>
          {i.lat !== null && i.lng !== null && <Spot lat={i.lat} lng={i.lng} place={i.location} />}
        </Panel>
      </aside>
    </div>
  );
}

function Spot({ lat, lng, place }: { lat: number; lng: number; place: string }) {
  return <LazyMap label={`Map showing ${place}`} pin={{ lat, lng }} className="mt-4 h-48 rounded-xl" />;
}
