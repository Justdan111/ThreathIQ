"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { IncidentRow, PageHeader, Panel, QueryState } from "@/components/common";
import { LazyMap } from "@/components/map-lazy";
import { inForce } from "@/components/official-alert";
import { SeverityMark } from "@/components/severity";
import type { Metric } from "@/lib/api";
import { fullDate, plural } from "@/lib/labels";
import { useMapPoints, useMe, useOfficial, useStats } from "@/lib/queries";

function Figure({ label, note, metric }: { label: string; note: string; metric: Metric }) {
  const c = metric.change === null ? null : Math.round(metric.change);
  return (
    <div className="p-5">
      <dt className="text-sm text-muted-foreground">{label}</dt>
      <dd className="mt-1 text-3xl font-bold tracking-tight">{metric.value.toLocaleString()}</dd>
      <dd className="mt-1 text-sm text-muted-foreground">{c === null ? note : c === 0 ? "Same as the week before" : `${c > 0 ? "Up" : "Down"} ${Math.abs(c)}% on the week before`}</dd>
    </div>
  );
}

export default function DashboardPage() {
  const router = useRouter();
  const me = useMe().data;
  const stats = useStats();
  const official = useOfficial();
  const active = (official.data?.updates ?? []).filter((u) => inForce(u, official.dataUpdatedAt));
  const points = useMapPoints("30");
  const s = stats.data;
  return (
    <>
      <PageHeader title={me ? `Hello, ${me.name.split(" ")[0]}` : "Overview"}>What people have reported over the last 30 days.</PageHeader>
      {active.length > 0 && (
        <Link href="/alerts" className="press mb-6 flex items-start gap-3 rounded-2xl border bg-card p-4">
          <SeverityMark severity={active[0].severity} className="mt-0.5 size-5" />
          <span className="min-w-0"><span className="block font-semibold">{active[0].title}</span><span className="text-sm text-muted-foreground">{active.length > 1 ? `And ${plural(active.length - 1, "other official alert")} in force` : `Official alert, in force until ${fullDate(active[0].expiresAt!)}`}</span></span>
        </Link>
      )}
      <QueryState query={stats} rows={6}>
        {s && (
          <div className="space-y-6">
            <dl className="grid grid-cols-2 rounded-2xl border bg-card lg:grid-cols-4 lg:divide-x">
              <Figure label="Active incidents" note="Last 30 days" metric={s.activeIncidents} />
              <Figure label="High-risk areas" note="2 or more serious incidents" metric={s.highRiskAreas} />
              <Figure label="Confirmations" note="From the community" metric={s.communityReports} />
              <Figure label="All reports" note="Since the start" metric={s.totalIncidents} />
            </dl>
            <div className="grid gap-6 lg:grid-cols-[3fr_2fr]">
              <section className="relative h-96 overflow-hidden rounded-2xl border lg:h-auto lg:min-h-130">
                <LazyMap label="Map of incidents" className="absolute inset-0" points={points.data} onSelect={(id) => id && router.push(`/threat/${id}`)} />
                <Link href="/map" className="glass press absolute left-3 top-3 rounded-lg border px-3 py-2 text-sm font-semibold">Open full map</Link>
              </section>
              <Panel title="Latest reports" action={<Link href="/threat" className="text-sm font-semibold text-primary hover:underline">See all</Link>}>
                <div className="-mx-3 -mb-2">
                  {s.recentIncidents.length ? s.recentIncidents.map((i) => <IncidentRow key={i.id} incident={i} />) : <p className="p-3 text-muted-foreground">No reports yet. If you see something, <Link href="/threat/report" className="font-semibold text-primary">report it</Link>.</p>}
                </div>
              </Panel>
            </div>
          </div>
        )}
      </QueryState>
    </>
  );
}
