"use client";

import Link from "next/link";
import { useState } from "react";
import { PageHeader, QueryState, Segmented } from "@/components/common";
import { OfficialAdmin } from "@/components/official-admin";
import { ReviewActions } from "@/components/review-actions";
import { SeverityBadge } from "@/components/severity";
import { isAdmin } from "@/lib/api";
import { categoryLabel, plural, timeAgo } from "@/lib/labels";
import { useAudit, useIncidents, useMe } from "@/lib/queries";

export default function ReviewPage() {
  const me = useMe().data;
  const [tab, setTab] = useState<"reports" | "official" | "activity">("reports");
  const allowed = isAdmin(me);
  return (
    <>
      <PageHeader title="Review">{allowed ? "Verifying a report alerts everyone who follows that area." : "Only admins can review reports."}</PageHeader>
      {allowed && (
        <>
          <div className="mb-6"><Segmented label="Show" value={tab} onChange={setTab} options={[{ value: "reports", label: "Reports" }, { value: "official", label: "Official alerts" }, { value: "activity", label: "Activity" }]} /></div>
          {tab === "reports" ? <Queue /> : tab === "official" ? <OfficialAdmin /> : <Activity />}
        </>
      )}
    </>
  );
}

function Queue() {
  const query = useIncidents({ status: "pending", sort: "severity", limit: "20" });
  const total = query.data?.pagination.total ?? 0;
  return (
    <section className="max-w-3xl">
      <h2 className="type-heading mb-3">{plural(total, "report")} to review</h2>
      <QueryState query={query} empty={query.data?.incidents.length === 0 && "You're all caught up."}>
        <ul className="space-y-4">
          {query.data?.incidents.map((i) => (
            <li key={i.id} className="rounded-2xl border bg-card p-5">
              <div className="mb-2 flex items-center justify-between gap-3"><SeverityBadge severity={i.severity} /><span className="text-sm text-muted-foreground">{timeAgo(i.createdAt)}</span></div>
              <h3 className="type-heading"><Link href={`/threat/${i.id}`} className="hover:underline">{i.title}</Link></h3>
              <p className="text-sm text-muted-foreground">{categoryLabel[i.category]} at {i.location}. Reported by {i.mine ? "you" : i.anonymous ? "someone who asked to stay anonymous" : i.reportedBy?.name ?? "a former member"}.</p>
              <p className="my-3 line-clamp-3">{i.description}</p>
              <p className="mb-4 text-sm text-muted-foreground">{i.confidence}% supported, {plural(i.confirmations, "confirmation")}, {plural(i.flags, "doubt")}</p>
              <ReviewActions incident={i} />
            </li>
          ))}
        </ul>
      </QueryState>
    </section>
  );
}

const ACTIONS: Record<string, string> = {
  "incident.verified": "verified", "incident.rejected": "rejected", "incident.resolved": "resolved", "incident.pending": "returned to review",
  "reporter.view": "looked up who reported", "comment.delete": "deleted a comment", "role.promote": "made an admin:",
  "update.published": "published the official alert", "update.dismissed": "dismissed the official alert",
  "twostep.on": "turned on two-step sign-in", "twostep.off": "turned off two-step sign-in", "user.delete": "Account deleted",
};

function Activity() {
  const query = useAudit();
  return (
    <section className="max-w-3xl">
      <QueryState query={query} empty={query.data?.length === 0 && "Nothing yet."}>
        <ul className="divide-y rounded-2xl border bg-card px-5">
          {query.data?.map((e) => (
            <li key={e.id} className="flex justify-between gap-4 py-3">
              <p className="min-w-0">{e.actor && <strong>{e.actor} </strong>}{ACTIONS[e.action] ?? e.action}{" "}
                {e.targetId.startsWith("inc_") ? <Link href={`/threat/${e.targetId}`} className="font-semibold text-primary hover:underline">{e.target || "a report"}</Link> : e.target !== e.actor && e.target}</p>
              <span className="shrink-0 text-sm text-muted-foreground">{timeAgo(e.createdAt)}</span>
            </li>
          ))}
        </ul>
      </QueryState>
    </section>
  );
}
