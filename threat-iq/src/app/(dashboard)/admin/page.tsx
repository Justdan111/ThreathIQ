"use client";

import Link from "next/link";
import { PageHeader, QueryState } from "@/components/common";
import { ReviewActions } from "@/components/review-actions";
import { SeverityBadge } from "@/components/severity";
import { categoryLabel, plural, timeAgo } from "@/lib/labels";
import { useIncidents, useMe } from "@/lib/queries";

export default function ReviewPage() {
  const me = useMe().data;
  const allowed = me?.role === "admin";
  return (
    <>
      <PageHeader title="Review">{allowed ? "Verifying a report alerts everyone who follows that area." : "Only admins can review reports."}</PageHeader>
      {allowed && <Queue />}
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
              <p className="text-sm text-muted-foreground">{categoryLabel[i.category]} at {i.location}. Reported by {i.reportedBy?.name ?? "a former member"}{i.anonymous && ", who asked to stay anonymous"}.</p>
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
