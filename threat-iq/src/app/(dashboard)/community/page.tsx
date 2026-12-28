"use client";

import { MessageSquare } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { FeedbackButtons } from "@/components/feedback-buttons";
import { IncidentRow, PageHeader, Panel, QueryState, Segmented } from "@/components/common";
import { Button } from "@/components/ui/button";
import type { Incident } from "@/lib/api";
import { plural } from "@/lib/labels";
import { useContributors, useIncidents } from "@/lib/queries";

export default function CommunityPage() {
  const [status, setStatus] = useState<"pending" | "verified">("pending");
  const people = useContributors();
  const query = useIncidents({ status, limit: "10" });
  return (
    <>
      <PageHeader title="Community">Were you nearby? Say what you know, so everyone can tell what to trust.</PageHeader>
      <div className="grid items-start gap-6 lg:grid-cols-[3fr_2fr]">
        <section>
          <Segmented label="Reports to show" value={status} onChange={setStatus} options={[{ value: "pending", label: "Needs feedback" }, { value: "verified", label: "Verified" }]} />
          <div className={`mt-4 transition-opacity ${query.isPlaceholderData ? "opacity-60" : ""}`}>
            <QueryState query={query} empty={query.data?.incidents.length === 0 && (status === "pending" ? "Every report has been reviewed." : "No verified reports yet.")}>
              <ul className="space-y-4">{query.data?.incidents.map((i) => <FeedbackCard key={i.id} incident={i} />)}</ul>
            </QueryState>
          </div>
        </section>
        <Panel title="Top contributors">
          <QueryState query={people} empty={people.data?.length === 0 && "People appear here once their reports or confirmations are verified."}>
            <ol className="divide-y">
              {people.data?.map((p, n) => (
                <li key={p.id} className="flex items-baseline gap-3 py-3">
                  <span className="w-5 text-muted-foreground tabular-nums">{n + 1}</span>
                  <div className="min-w-0"><p className="font-semibold">{p.name}</p>{p.organization && <p className="text-sm text-muted-foreground">{p.organization}</p>}
                    <p className="text-sm text-muted-foreground">{plural(p.verifiedReports, "verified report")}, {plural(p.confirmations, "correct confirmation")}</p></div>
                </li>
              ))}
            </ol>
          </QueryState>
          <p className="mt-3 text-sm text-muted-foreground">Anonymous reports are never counted here.</p>
        </Panel>
      </div>
    </>
  );
}

function FeedbackCard({ incident: i }: { incident: Incident }) {
  return (
    <li className="rounded-2xl border bg-card p-1.5">
      <IncidentRow incident={i} />
      <p className="line-clamp-2 px-3.5 text-muted-foreground">{i.description}</p>
      <div className="flex flex-wrap gap-2 p-3.5">
        <FeedbackButtons incident={i} className="flex flex-wrap gap-2" />
        <Button asChild variant="ghost"><Link href={`/threat/${i.id}#comments`}><MessageSquare />Comment</Link></Button>
      </div>
    </li>
  );
}
