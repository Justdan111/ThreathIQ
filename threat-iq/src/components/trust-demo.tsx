"use client";

import { MapPin } from "lucide-react";
import { useState } from "react";
import { Meter } from "./common";
import { SeverityBadge } from "./severity";

// The same points the API awards (backend/internal/score/score.go).
const SIGNALS = [
  { label: "A pin on the map", points: 8 },
  { label: "A full description", points: 10 },
  { label: "A photo", points: 12 },
  { label: "Three neighbours confirm it", points: 18 },
  { label: "A reporter with a good record", points: 15 },
];
const BASE = 25;

export function TrustDemo() {
  const [on, setOn] = useState([true, false, false, false, false]);
  const score = SIGNALS.reduce((n, s, i) => n + (on[i] ? s.points : 0), BASE);
  return (
    <div className="rounded-3xl border bg-card p-6 shadow-xl shadow-foreground/5">
      <p className="mb-4 text-sm text-muted-foreground">Try it: what makes a report believable?</p>
      <SeverityBadge severity="high" />
      <h2 className="type-heading mt-2">Flooding on the main road</h2>
      <p className="mt-1 flex items-center gap-1 text-sm text-muted-foreground"><MapPin className="size-3.5" aria-hidden />Example report</p>
      <div className="my-5">
        <p className="mb-2 flex items-baseline justify-between"><span className="font-semibold">Support</span><output className="text-4xl font-bold tracking-tight tabular-nums">{score}%</output></p>
        <Meter value={score} label="Support for the example report" />
      </div>
      <fieldset className="-mx-2">
        <legend className="sr-only">Add supporting signals</legend>
        {SIGNALS.map((s, i) => (
          <label key={s.label} className="press flex cursor-pointer items-center gap-3 rounded-lg px-2 py-2.5 hover:bg-muted">
            <input type="checkbox" checked={on[i]} onChange={() => setOn(on.map((v, n) => (n === i ? !v : v)))} className="size-5 accent-primary" />
            {s.label}<span className="ml-auto text-sm text-muted-foreground tabular-nums">+{s.points}</span>
          </label>
        ))}
      </fieldset>
    </div>
  );
}
