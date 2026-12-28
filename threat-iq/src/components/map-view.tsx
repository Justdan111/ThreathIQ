"use client";

import "maplibre-gl/dist/maplibre-gl.css";
import type * as GeoJSON from "geojson";
import type { GeoJSONSource, Map as MapLibre, MapGeoJSONFeature, Marker } from "maplibre-gl";
import { useTheme } from "next-themes";
import { useEffect, useRef, useState } from "react";
import type { MapPoint, Severity } from "@/lib/api";
import { SEVERITIES } from "@/lib/labels";
import { cn } from "@/lib/utils";
import { severityPath } from "./severity";

export type Point = { lat: number; lng: number };
type Props = {
  label: string;
  points?: MapPoint[];
  heat?: boolean;
  onSelect?: (id: string | null) => void;
  /** One chosen spot, with an optional radius drawn round it. */
  pin?: Point | null;
  radiusKm?: number;
  /** Draw only the radius, for a spot that isn't exact. */
  approximate?: boolean;
  onPick?: (p: Point) => void;
  className?: string;
};

const NIGERIA: [[number, number], [number, number]] = [[2.6, 4.1], [14.8, 13.9]];
const css = (name: string) => getComputedStyle(document.documentElement).getPropertyValue(`--${name}`).trim();

function signImage(severity: Severity) {
  const c = document.createElement("canvas");
  c.width = c.height = 56;
  const g = c.getContext("2d")!;
  g.scale(2, 2);
  g.translate(2, 2);
  const path = new Path2D(severityPath[severity]);
  g.lineJoin = "round";
  g.lineWidth = 3;
  g.strokeStyle = "#fff";
  g.stroke(path);
  g.fillStyle = css(severity);
  g.fill(path);
  return g.getImageData(0, 0, 56, 56);
}

function circle({ lat, lng }: Point, km: number): GeoJSON.Feature {
  const ring = Array.from({ length: 65 }, (_, i) => {
    const a = (i / 64) * 2 * Math.PI;
    return [lng + (km / (111.32 * Math.cos((lat * Math.PI) / 180))) * Math.cos(a), lat + (km / 110.57) * Math.sin(a)];
  });
  return { type: "Feature", properties: {}, geometry: { type: "Polygon", coordinates: [ring] } };
}
const collection = (features: GeoJSON.Feature[]): GeoJSON.FeatureCollection => ({ type: "FeatureCollection", features });

/** Copies the current props onto the map. Safe to call again at any time. */
function sync(map: MapLibre, p: Props) {
  const incidents = map.getSource<GeoJSONSource>("incidents");
  if (!incidents) return;
  const data = collection((p.points ?? []).map((i) => ({
    type: "Feature", geometry: { type: "Point", coordinates: [i.lng, i.lat] },
    properties: { id: i.id, severity: i.severity, weight: 4 - SEVERITIES.indexOf(i.severity) },
  })));
  incidents.setData(data);
  map.getSource<GeoJSONSource>("incidents-all")?.setData(data);
  map.getSource<GeoJSONSource>("area")?.setData(collection(p.pin && p.radiusKm ? [circle(p.pin, p.radiusKm)] : []));
  map.setLayoutProperty("heat", "visibility", p.heat ? "visible" : "none");
  for (const id of ["clusters", "cluster-count", "signs"]) map.setLayoutProperty(id, "visibility", p.heat ? "none" : "visible");
}

function addLayers(map: MapLibre, dark: boolean) {
  if (map.getSource("incidents")) return;
  for (const s of SEVERITIES) if (!map.hasImage(s)) map.addImage(s, signImage(s), { pixelRatio: 2 });
  const primary = css("primary");
  map.addSource("area", { type: "geojson", data: collection([]) });
  map.addSource("incidents", { type: "geojson", data: collection([]), cluster: true, clusterRadius: 44, clusterMaxZoom: 13 });
  map.addSource("incidents-all", { type: "geojson", data: collection([]) });
  map.addLayer({ id: "area", type: "fill", source: "area", paint: { "fill-color": primary, "fill-opacity": 0.14 } });
  map.addLayer({ id: "heat", type: "heatmap", source: "incidents-all", layout: { visibility: "none" }, paint: {
    "heatmap-weight": ["/", ["get", "weight"], 4],
    "heatmap-radius": ["interpolate", ["linear"], ["zoom"], 5, 22, 12, 48],
    "heatmap-opacity": 0.75,
    // One hue; density moves away from the basemap, darker on light and brighter on dark.
    "heatmap-color": ["interpolate", ["linear"], ["heatmap-density"], 0, "rgba(200,80,10,0)", 0.25, dark ? "rgba(130,45,10,0.7)" : "rgba(236,160,110,0.6)", 0.6, "rgb(212,96,30)", 1, dark ? "rgb(255,200,150)" : "rgb(130,40,5)"],
  } });
  map.addLayer({ id: "clusters", type: "circle", source: "incidents", filter: ["has", "point_count"], paint: {
    "circle-color": primary, "circle-radius": ["step", ["get", "point_count"], 16, 10, 20, 50, 26], "circle-stroke-width": 2, "circle-stroke-color": "#fff" } });
  map.addLayer({ id: "cluster-count", type: "symbol", source: "incidents", filter: ["has", "point_count"],
    layout: { "text-field": ["get", "point_count_abbreviated"], "text-font": ["Noto Sans Bold"], "text-size": 13, "text-allow-overlap": true }, paint: { "text-color": css("primary-foreground") } });
  map.addLayer({ id: "signs", type: "symbol", source: "incidents", filter: ["!", ["has", "point_count"]],
    layout: { "icon-image": ["get", "severity"], "icon-size": 0.9, "icon-allow-overlap": true, "symbol-sort-key": ["get", "weight"] } });
}

export default function MapView(props: Props) {
  const { resolvedTheme } = useTheme();
  const box = useRef<HTMLDivElement>(null);
  const map = useRef<MapLibre | null>(null);
  const marker = useRef<Marker | null>(null);
  const latest = useRef(props);
  const [failed, setFailed] = useState(false);
  const { label, className, points, heat, pin, radiusKm, approximate } = props;

  useEffect(() => { latest.current = props; });

  useEffect(() => {
    if (!resolvedTheme || !box.current) return;
    let gone = false;
    let instance: MapLibre | undefined;
    void import("maplibre-gl").then((gl) => {
      if (gone || !box.current) return;
      gl.setWorkerUrl("/maplibre/maplibre-gl-worker.mjs"); // see scripts/copy-map-worker.mjs
      const start = latest.current.pin;
      instance = new gl.Map({
        container: box.current,
        style: `https://tiles.openfreemap.org/styles/${resolvedTheme === "dark" ? "dark" : "positron"}`,
        ...(start ? { center: [start.lng, start.lat] as [number, number], zoom: latest.current.approximate ? 11.3 : 12 } : { bounds: NIGERIA, fitBoundsOptions: { padding: 20 } }),
        attributionControl: { compact: true },
        cooperativeGestures: Boolean(latest.current.onPick), // don't trap scrolling inside a form
      });
      const m = instance;
      map.current = m;
      m.addControl(new gl.NavigationControl({ showCompass: false }), "top-right");
      m.on("style.load", () => { addLayers(m, resolvedTheme === "dark"); sync(m, latest.current); });
      marker.current = new gl.Marker({ color: css("primary") });
      if (start && !latest.current.approximate) marker.current.setLngLat([start.lng, start.lat]).addTo(m);

      const hit = (point: { x: number; y: number }): MapGeoJSONFeature | undefined => {
        if (!m.getLayer("signs") || latest.current.heat) return;
        // A target wider than the sign itself, for fingers.
        return m.queryRenderedFeatures([[point.x - 10, point.y - 10], [point.x + 10, point.y + 10]], { layers: ["signs", "clusters"] })[0];
      };
      m.on("click", async (e) => {
        const now = latest.current;
        if (now.onPick) return now.onPick({ lat: e.lngLat.lat, lng: e.lngLat.wrap().lng });
        const f = hit(e.point);
        if (!f) return now.onSelect?.(null);
        const center = (f.geometry as GeoJSON.Point).coordinates as [number, number];
        if (f.properties.cluster_id === undefined) return now.onSelect?.(f.properties.id);
        const zoom = await m.getSource<GeoJSONSource>("incidents")!.getClusterExpansionZoom(f.properties.cluster_id);
        m.easeTo({ center, zoom: zoom + 0.3 });
      });
      m.on("mousemove", (e) => { m.getCanvas().style.cursor = latest.current.onPick ? "crosshair" : hit(e.point) ? "pointer" : ""; });
    }).catch(() => setFailed(true));
    return () => { gone = true; instance?.remove(); map.current = null; marker.current = null; };
  }, [resolvedTheme]);

  useEffect(() => { if (map.current) sync(map.current, latest.current); }, [points, heat, pin, radiusKm]);

  useEffect(() => {
    if (!map.current || !marker.current) return;
    if (!pin) { marker.current.remove(); return; }
    if (approximate) return;
    marker.current.setLngLat([pin.lng, pin.lat]).addTo(map.current);
    map.current.easeTo({ center: [pin.lng, pin.lat], zoom: Math.max(map.current.getZoom(), 11) });
  }, [pin, approximate]);

  if (failed) return <div className={cn("grid place-items-center rounded-2xl bg-muted p-6 text-center text-muted-foreground", className)}>The map can&apos;t be shown in this browser. Everything else still works.</div>;
  // MapLibre sets position on its own element, so sizing goes on a wrapper.
  return <div className={cn("relative overflow-hidden", className)}><div ref={box} role="region" aria-label={label} className="size-full" /></div>;
}
