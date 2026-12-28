"use client";

import { AnimatePresence, motion, type PanInfo } from "motion/react";
import { X } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { NativeSelect, Notice, Segmented } from "@/components/common";
import { LazyMap } from "@/components/map-lazy";
import { SeverityBadge, SeverityMark, StatusBadge } from "@/components/severity";
import { Button } from "@/components/ui/button";
import { categoryLabel, SEVERITIES, severityLabel, timeAgo } from "@/lib/labels";
import { useMapPoints } from "@/lib/queries";

// Where a flick would come to rest: Apple's scroll-deceleration formula.
const project = (velocity: number, rate = 0.99) => (velocity / 1000) * (rate / (1 - rate));

export default function MapPage() {
  const [days, setDays] = useState("30");
  const [severity, setSeverity] = useState("");
  const [view, setView] = useState<"signs" | "heat">("signs");
  const [selected, setSelected] = useState<string | null>(null);
  const query = useMapPoints(days);
  const [points, chosen] = [query.data?.filter((p) => !severity || p.severity === severity), query.data?.find((p) => p.id === selected)];
  const dragEnd = (_: unknown, info: PanInfo) => { if (info.offset.y + project(info.velocity.y) > 90) setSelected(null); };
  return (
    <>
      <h1 className="sr-only">Incident map</h1>
      <div className="relative h-[calc(100dvh-10.5rem)] min-h-105 overflow-hidden rounded-2xl border md:h-[calc(100dvh-7rem)]">
        <LazyMap label="Incident map" className="absolute inset-0" points={points} heat={view === "heat"} onSelect={setSelected} />
        <div className="glass absolute left-3 top-3 grid max-w-[calc(100%-5rem)] grid-cols-2 gap-2 rounded-2xl sm:flex border p-2 shadow-lg">
          <div className="col-span-2"><Segmented label="Map view" value={view} onChange={(v) => { setView(v); setSelected(null); }} options={[{ value: "signs", label: "Incidents" }, { value: "heat", label: "Heatmap" }]} /></div>
          <NativeSelect aria-label="Period" className="h-10 min-w-0 px-2 sm:px-3" value={days} onChange={(e) => setDays(e.target.value)}><option value="1">Last 24 hours</option><option value="7">Last 7 days</option><option value="30">Last 30 days</option><option value="365">Last year</option></NativeSelect>
          <NativeSelect aria-label="Severity" className="h-10 min-w-0 px-2 sm:px-3" value={severity} onChange={(e) => setSeverity(e.target.value)}><option value="">Any severity</option>{SEVERITIES.map((s) => <option key={s} value={s}>{severityLabel[s]}</option>)}</NativeSelect>
        </div>
        {query.error && !query.data && <div className="absolute inset-x-4 top-32 mx-auto max-w-sm"><Notice tone="error">{query.error.message}</Notice></div>}
        {points?.length === 0 && <div className="absolute inset-x-4 top-32 mx-auto max-w-sm text-center"><Notice>No pinned incidents for these filters.</Notice></div>}
        {view === "signs" && (
          <ul aria-label="Severity key" className="glass absolute bottom-3 left-3 hidden gap-4 rounded-xl border px-3.5 py-2.5 text-sm font-medium sm:flex">
            {SEVERITIES.map((s) => <li key={s} className="flex items-center gap-1.5"><SeverityMark severity={s} />{severityLabel[s]}</li>)}
          </ul>
        )}
        <AnimatePresence>
          {chosen && (
            <motion.section key="card" aria-label="Selected incident" drag="y" dragConstraints={{ top: 0, bottom: 0 }} dragElastic={{ top: 0.08, bottom: 1 }} onDragEnd={dragEnd}
              initial={{ y: "115%" }} animate={{ y: 0 }} exit={{ y: "115%" }}
              className="absolute inset-x-3 bottom-12 z-10 touch-none rounded-2xl border bg-popover p-4 shadow-xl sm:left-auto sm:w-96">
              <div aria-hidden className="mx-auto mb-3 h-1 w-9 rounded-full bg-input/50" />
              <Button variant="ghost" size="icon" aria-label="Close" className="absolute right-2 top-2 rounded-full" onClick={() => setSelected(null)}><X /></Button>
              <div className="flex items-center gap-3"><SeverityBadge severity={chosen.severity} /><StatusBadge status={chosen.status} /></div>
              <h2 className="type-heading mt-2 pr-8">{chosen.title}</h2>
              <p className="mt-1 text-sm text-muted-foreground">{categoryLabel[chosen.category]} at {chosen.location}, {timeAgo(chosen.createdAt)}</p>
              <Button asChild className="mt-4 w-full"><Link href={`/threat/${chosen.id}`} draggable={false}>View incident</Link></Button>
            </motion.section>
          )}
        </AnimatePresence>
      </div>
      <p className="mt-3 text-sm text-muted-foreground">Signs show the general area, not the exact spot. Prefer a list? <Link href="/threat" className="font-semibold text-primary hover:underline">Browse all incidents</Link>, including those without a pin.</p>
    </>
  );
}
