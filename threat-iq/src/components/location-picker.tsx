"use client";

import { LocateFixed } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { LazyMap } from "./map-lazy";
import type { Point } from "./map-view";

export function LocationPicker({ value, onChange, radiusKm }: { value: Point | null; onChange: (p: Point | null) => void; radiusKm?: number }) {
  const [finding, setFinding] = useState(false);
  const locate = () => {
    if (!navigator.geolocation) { toast.error("This browser can't share a location. Tap the map instead."); return; }
    setFinding(true);
    navigator.geolocation.getCurrentPosition(
      (p) => { setFinding(false); onChange({ lat: p.coords.latitude, lng: p.coords.longitude }); },
      () => { setFinding(false); toast.error("Couldn't get your location. Tap the map instead."); },
      { enableHighAccuracy: true, timeout: 10_000 },
    );
  };
  return (
    <div className="space-y-2">
      <LazyMap label="Choose a spot on the map" pin={value} radiusKm={radiusKm} onPick={onChange} className="h-64 rounded-xl border" />
      <div className="flex flex-wrap items-center gap-2">
        <Button type="button" variant="outline" size="sm" disabled={finding} onClick={locate}><LocateFixed />{finding ? "Finding you…" : "Use my location"}</Button>
        {value ? <Button type="button" variant="ghost" size="sm" onClick={() => onChange(null)}>Remove pin</Button> : <span className="text-sm text-muted-foreground">or tap the map to drop a pin</span>}
      </div>
    </div>
  );
}
