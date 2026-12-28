"use client";

import { Check, Flag } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { Incident } from "@/lib/api";
import { useMe, useVote } from "@/lib/queries";

/** Lets someone back up or doubt a report. Pressing the same answer again withdraws it. */
export function FeedbackButtons({ incident: i, className }: { incident: Incident; className?: string }) {
  const vote = useVote(i.id);
  const me = useMe().data;
  if (i.mine || i.detailsRemoved || (i.status !== "pending" && i.status !== "verified")) return null;
  const disabled = vote.isPending || !me?.emailVerified;
  return (
    <div className={className}>
      <Button aria-pressed={i.myVote === "confirm"} variant={i.myVote === "confirm" ? "default" : "outline"} disabled={disabled} onClick={() => vote.mutate(i.myVote === "confirm" ? "" : "confirm")}><Check />{i.myVote === "confirm" ? "You confirmed this" : "I can confirm this"}</Button>
      <Button aria-pressed={i.myVote === "flag"} variant={i.myVote === "flag" ? "secondary" : "ghost"} disabled={disabled} onClick={() => vote.mutate(i.myVote === "flag" ? "" : "flag")}><Flag />{i.myVote === "flag" ? "You doubted this" : "This looks wrong"}</Button>
    </div>
  );
}
