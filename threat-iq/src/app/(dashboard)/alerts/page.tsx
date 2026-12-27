"use client";

import { Phone } from "lucide-react";
import { PageHeader, Panel, QueryState } from "@/components/common";
import { inForce, OfficialAlert } from "@/components/official-alert";
import { timeAgo } from "@/lib/labels";
import { useOfficial } from "@/lib/queries";

const LINES = [
  { label: "Emergency, any service", number: "112", tel: "112" },
  { label: "Disasters (NEMA)", number: "0800 2255 6362", tel: "080022556362" },
];
const STALE = 60 * 60 * 1000;

export default function OfficialAlertsPage() {
  const query = useOfficial();
  const { updates = [], sources = [] } = query.data ?? {};
  const now = query.dataUpdatedAt;
  const active = updates.filter((u) => inForce(u, now));
  const earlier = updates.filter((u) => !inForce(u, now));
  return (
    <>
      <PageHeader title="Official alerts">Warnings and news from government agencies and international bodies.</PageHeader>
      <div className="grid items-start gap-6 lg:grid-cols-[3fr_2fr]">
        <div className="space-y-8">
          <QueryState query={query}>
            <section>
              <h2 className="type-heading mb-3">In force now</h2>
              {active.length ? <ul className="space-y-4">{active.map((u) => <OfficialAlert key={u.id} update={u} sources={sources} />)}</ul>
                : <p className="rounded-2xl border bg-card p-5 text-muted-foreground">No official warnings that we know of. Stay alert: agencies don&apos;t always publish online.</p>}
            </section>
            {earlier.length > 0 && <section><h2 className="type-heading mb-3">Earlier</h2><ul className="space-y-4">{earlier.map((u) => <OfficialAlert key={u.id} update={u} sources={sources} />)}</ul></section>}
          </QueryState>
        </div>
        <div className="space-y-6 lg:sticky lg:top-20">
          <Panel title="In danger? Call">
            <ul className="space-y-2">
              {LINES.map((l) => (
                <li key={l.tel}><a href={`tel:${l.tel}`} className="press flex items-center gap-3 rounded-xl bg-secondary p-3.5"><Phone className="size-5 text-primary" aria-hidden /><span><span className="block text-lg font-bold leading-tight">{l.number}</span><span className="text-sm text-muted-foreground">{l.label}</span></span></a></li>
              ))}
            </ul>
          </Panel>
          {query.data && (
            <Panel title="Sources we check">
              <ul className="space-y-3 text-sm">
                {sources.filter((s) => s.automatic).map((s) => {
                  const stale = !s.checkedAt || now - new Date(s.checkedAt).getTime() > STALE;
                  return <li key={s.key}><p className="font-semibold">{s.name}</p><p className={stale ? "text-destructive" : "text-muted-foreground"}>{!s.checkedAt ? "Not reached yet" : stale ? `Can't be reached. Last read ${timeAgo(s.checkedAt)}` : `Read ${timeAgo(s.checkedAt)}`}</p></li>;
                })}
              </ul>
              <p className="mt-4 text-sm text-muted-foreground">Weather and disaster warnings appear automatically. Admins check agency news first, and post for the police and other agencies.</p>
            </Panel>
          )}
        </div>
      </div>
    </>
  );
}
