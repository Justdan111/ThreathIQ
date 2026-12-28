"use client";

import { useState } from "react";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { PageHeader, Panel, QueryState, Segmented } from "@/components/common";
import { SeverityMark } from "@/components/severity";
import type { Analytics } from "@/lib/api";
import { categoryLabel, SEVERITIES, severityLabel, statusLabel } from "@/lib/labels";
import { useAnalytics } from "@/lib/queries";

const day = (iso: string) => new Date(`${iso}T00:00:00Z`).toLocaleDateString("en-NG", { day: "numeric", month: "short", timeZone: "UTC" });
const STACK = [...SEVERITIES].reverse(); // least severe at the base

export default function TrendsPage() {
  const [days, setDays] = useState<"7" | "30" | "90">("30");
  const query = useAnalytics(days);
  const d = query.data;
  return (
    <>
      <PageHeader title="Trends" action={<Segmented label="Period" value={days} onChange={setDays} options={[{ value: "7", label: "7 days" }, { value: "30", label: "30 days" }, { value: "90", label: "90 days" }]} />}>
        More reports can mean more incidents, or more people reporting. Rejected reports are left out.
      </PageHeader>
      <QueryState query={query} rows={5}>
        {d && (
          <div className={`grid gap-6 transition-opacity lg:grid-cols-2 ${query.isPlaceholderData ? "opacity-60" : ""}`}>
            <Panel title="Reports per day" className="lg:col-span-2"><Daily data={d.daily} /></Panel>
            <Panel title="By type"><Bars rows={d.categories.map((c) => ({ label: categoryLabel[c.key], count: c.count }))} /></Panel>
            <Panel title="Most reported places"><Bars rows={d.locations.map((l) => ({ label: l.key, count: l.count }))} /></Panel>
            <Panel title="Review status"><Bars rows={d.statuses.map((s) => ({ label: statusLabel[s.key], count: s.count }))} /></Panel>
            <Panel title="Typical time to review">
              {d.medianReviewHours === null ? <p className="text-muted-foreground">Nothing has been reviewed in this period.</p> : <>
                <p className="text-4xl font-bold tracking-tight">{d.medianReviewHours < 1 ? `${Math.max(1, Math.round(d.medianReviewHours * 60))} min` : `${d.medianReviewHours.toFixed(d.medianReviewHours < 10 ? 1 : 0)} hours`}</p>
                <p className="mt-1 text-muted-foreground">Half of reviewed reports were checked faster than this.</p></>}
            </Panel>
          </div>
        )}
      </QueryState>
    </>
  );
}

function Daily({ data }: { data: Analytics["daily"] }) {
  return (
    <>
      <ul className="mb-3 flex flex-wrap gap-4 text-sm">{SEVERITIES.map((s) => <li key={s} className="flex items-center gap-1.5"><SeverityMark severity={s} />{severityLabel[s]}</li>)}</ul>
      <div className="h-64" aria-hidden>
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={data} margin={{ left: -24, right: 0, top: 4, bottom: 0 }} maxBarSize={24} accessibilityLayer={false}>
            <CartesianGrid vertical={false} stroke="var(--border)" />
            <XAxis dataKey="date" tickFormatter={day} tickLine={false} axisLine={{ stroke: "var(--border)" }} tick={{ fill: "var(--muted-foreground)", fontSize: 12 }} minTickGap={24} />
            <YAxis allowDecimals={false} tickLine={false} axisLine={false} tick={{ fill: "var(--muted-foreground)", fontSize: 12 }} />
            <Tooltip cursor={{ fill: "var(--muted)" }} content={({ active, payload }) => {
              const row = payload?.[0]?.payload as Analytics["daily"][number] | undefined;
              return active && row ? (
                <div className="rounded-lg border bg-popover p-3 text-sm shadow-lg"><p className="mb-1 font-semibold">{day(row.date)}</p>
                  {SEVERITIES.map((s) => <p key={s} className="flex items-center gap-2"><SeverityMark severity={s} className="size-3" />{severityLabel[s]}<span className="ml-auto pl-4 tabular-nums">{row[s]}</span></p>)}</div>
              ) : null;
            }} />
            {STACK.map((s) => <Bar key={s} dataKey={s} stackId="day" fill={`var(--${s})`} stroke="var(--card)" strokeWidth={1} isAnimationActive={false} />)}
          </BarChart>
        </ResponsiveContainer>
      </div>
      <details className="mt-4 text-sm">
        <summary className="cursor-pointer font-semibold text-primary">Show as a table</summary>
        <div className="mt-3 max-h-72 overflow-auto"><table className="w-full text-left tabular-nums">
          <thead><tr><th className="py-1.5">Day</th>{SEVERITIES.map((s) => <th key={s} className="py-1.5">{severityLabel[s]}</th>)}</tr></thead>
          <tbody>{data.map((r) => <tr key={r.date} className="border-t"><th scope="row" className="py-1.5 font-normal">{day(r.date)}</th>{SEVERITIES.map((s) => <td key={s}>{r[s]}</td>)}</tr>)}</tbody>
        </table></div>
      </details>
    </>
  );
}

function Bars({ rows }: { rows: { label: string; count: number }[] }) {
  const top = Math.max(1, ...rows.map((r) => r.count));
  if (!rows.length) return <p className="text-muted-foreground">No reports in this period.</p>;
  return (
    <ul className="space-y-3">
      {rows.map((r) => (
        <li key={r.label}>
          <div className="mb-1 flex justify-between gap-4 text-sm"><span className="truncate">{r.label}</span><span className="font-semibold tabular-nums">{r.count}</span></div>
          <div className="h-2 rounded-r bg-primary" style={{ width: `${(r.count / top) * 100}%` }} />
        </li>
      ))}
    </ul>
  );
}
