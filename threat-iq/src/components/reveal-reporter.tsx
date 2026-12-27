"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";
import { api, type Person } from "@/lib/api";
import { useAction } from "@/lib/queries";

/** Asks before naming an anonymous reporter, because the API records every look. */
export function RevealReporter({ id }: { id: string }) {
  const [asking, setAsking] = useState(false);
  const [name, setName] = useState<string | null>(null);
  const reveal = useAction(async () => setName((await api<Person>(`/incidents/${id}/reporter`, { method: "POST" })).name), ["audit"]);
  return (
    <div className="mt-4 border-t pt-4 text-sm">
      {name ? <p>Reported by <strong>{name}</strong>. Please don&apos;t share this.</p>
        : asking ? (
          <>
            <p className="mb-3">They asked to stay anonymous. Looking is recorded in the activity log with your name.</p>
            <div className="flex gap-2"><Button size="sm" disabled={reveal.isPending} onClick={() => reveal.mutate(undefined)}>Show name</Button><Button size="sm" variant="ghost" onClick={() => setAsking(false)}>Cancel</Button></div>
          </>
        ) : <Button size="sm" variant="outline" onClick={() => setAsking(true)}>Who reported this?</Button>}
    </div>
  );
}
