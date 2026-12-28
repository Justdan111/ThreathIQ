"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";
import type { Incident } from "@/lib/api";
import { useReview } from "@/lib/queries";
import { Field, Textarea } from "./common";

/** What an admin can do with a report in its current state. */
export function ReviewActions({ incident: i }: { incident: Incident }) {
  const review = useReview();
  const [rejecting, setRejecting] = useState(false);
  const [note, setNote] = useState("");
  const go = (status: string) => review.mutate({ id: i.id, status, note: status === "rejected" ? note : "" }, { onSuccess: () => { setRejecting(false); setNote(""); } });
  if (i.mine) return <p className="text-sm text-muted-foreground">This is your own report, so another admin has to review it.</p>;
  if (rejecting) return (
    <div className="space-y-3">
      <Field label="Why are you rejecting it?" hint="The person who reported it will see this.">{(p) => <Textarea {...p} autoFocus rows={2} maxLength={500} value={note} onChange={(e) => setNote(e.target.value)} />}</Field>
      <div className="flex gap-2">
        <Button variant="destructive" disabled={!note.trim() || review.isPending} onClick={() => go("rejected")}>Reject report</Button>
        <Button variant="ghost" onClick={() => { setRejecting(false); setNote(""); }}>Cancel</Button>
      </div>
    </div>
  );
  return (
    <div className="flex flex-wrap gap-2">
      {i.detailsRemoved && i.status !== "verified" && <p className="w-full text-sm text-muted-foreground">Too old to verify, because its details have been deleted.</p>}
      {i.status === "pending" && !i.detailsRemoved && <Button disabled={review.isPending} onClick={() => go("verified")}>Verify report</Button>}
      {i.status === "verified" && <Button disabled={review.isPending} onClick={() => go("resolved")}>Mark as resolved</Button>}
      {i.status === "resolved" && !i.detailsRemoved && <Button variant="outline" disabled={review.isPending} onClick={() => go("verified")}>Reopen</Button>}
      {i.status === "rejected" && <Button variant="outline" disabled={review.isPending} onClick={() => go("pending")}>Return to review</Button>}
      {(i.status === "pending" || i.status === "verified") && <Button variant="outline" onClick={() => setRejecting(true)}>Reject…</Button>}
    </div>
  );
}
