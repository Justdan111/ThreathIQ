"use client";

import dynamic from "next/dynamic";

// The map library is large and browser-only, so it loads when a map is shown.
export const LazyMap = dynamic(() => import("./map-view"), { ssr: false, loading: () => <div className="size-full min-h-48 animate-pulse bg-muted" /> });
