"use client";

import { MapPin, Trash2 } from "lucide-react";
import Link from "next/link";
import { use, useRef } from "react";
import { Field, Meter, Notice, Panel, QueryState, Textarea } from "@/components/common";
import { FeedbackButtons } from "@/components/feedback-buttons";
import { LazyMap } from "@/components/map-lazy";
import { RevealReporter } from "@/components/reveal-reporter";
import { ReviewActions } from "@/components/review-actions";
import { SeverityBadge, StatusBadge } from "@/components/severity";
import { Button } from "@/components/ui/button";
import { api, isAdmin, type Incident, type User } from "@/lib/api";
import { categoryLabel, fullDate, plural, RETENTION_DAYS, timeAgo } from "@/lib/labels";
import { useAction, useComments, useIncident, useMe } from "@/lib/queries";

export default function IncidentPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const query = useIncident(id);
  const me = useMe().data;
  return (
    <>
      <Link href="/threat" className="mb-4 inline-block text-sm font-semibold text-primary hover:underline">All incidents</Link>
      <QueryState query={query} rows={5}>{query.data && me && <Detail incident={query.data} me={me} />}</QueryState>
    </>
  );
}

function Detail({ incident: i, me }: { incident: Incident; me: User }) {
  const admin = isAdmin(me);
  const reporter = i.mine ? "you" : i.reportedBy ? i.reportedBy.name : i.anonymous ? "someone who chose to stay anonymous" : "a former member";
  return (
    <div className="grid items-start gap-6 lg:grid-cols-[1fr_20rem]">
      <article className="min-w-0 space-y-6">
        <header>
          <div className="mb-3 flex flex-wrap items-center gap-3"><SeverityBadge severity={i.severity} /><StatusBadge status={i.status} /></div>
          <h1 className="type-title">{i.title}</h1>
          <p className="mt-2 text-muted-foreground">{categoryLabel[i.category]}, reported <time dateTime={i.createdAt} title={fullDate(i.createdAt)}>{timeAgo(i.createdAt)}</time> by {reporter}</p>
        </header>
        {i.status === "rejected" && <Notice tone="error">Rejected by an admin{i.reviewNote && `: ${i.reviewNote}`}</Notice>}
        {i.detailsRemoved && <Notice>This report is more than {RETENTION_DAYS} days old, so its photos and exact location have been deleted.</Notice>}
        {i.status === "pending" && <Notice>No admin has checked this yet. Treat it as a warning, not a fact.</Notice>}
        <p className="max-w-[70ch] whitespace-pre-wrap break-words leading-relaxed">{i.description}</p>
        {!!i.evidence?.length && (
          <ul aria-label="Photos" className="grid grid-cols-2 gap-3 sm:grid-cols-3">
            {i.evidence.map((e, n) => (
              <li key={e.id}><a href={`/api/v1/evidence/${e.id}`} target="_blank" className="press block overflow-hidden rounded-xl border">
                {/* Private images need the session cookie, which the Next image optimizer doesn't send. */}
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img src={`/api/v1/evidence/${e.id}`} alt={`Photo ${n + 1} from the report`} width={e.width} height={e.height} loading="lazy" className="aspect-4/3 w-full object-cover" />
              </a></li>
            ))}
          </ul>
        )}
        <Comments id={i.id} me={me} />
      </article>

      <aside className="space-y-4 lg:sticky lg:top-20">
        <Panel title="How well supported">
          <div className="mb-2 flex items-baseline justify-between"><span className="text-3xl font-bold tracking-tight">{i.confidence}%</span><span className="text-sm text-muted-foreground">{plural(i.confirmations, "confirmation")}{i.flags > 0 && `, ${plural(i.flags, "doubt")}`}</span></div>
          <Meter value={i.confidence} label="Support for this report" />
          <p className="mt-3 text-sm text-muted-foreground">Based on detail, location, photos, confirmations and the reporter&apos;s record. It isn&apos;t proof.</p>
          <FeedbackButtons incident={i} className="mt-4 grid gap-2" />
        </Panel>
        {admin && <Panel title="Review"><ReviewActions incident={i} />{i.anonymous && !i.mine && !i.detailsRemoved && <RevealReporter id={i.id} />}</Panel>}
        <Panel title="Where">
          <p className="flex gap-2"><MapPin className="mt-0.5 size-4.5 shrink-0 text-muted-foreground" aria-hidden />{i.location}</p>
          {i.lat !== null && i.lng !== null && <Spot lat={i.lat} lng={i.lng} place={i.location} approximate={i.approximate} />}
        </Panel>
      </aside>
    </div>
  );
}

function Spot({ lat, lng, place, approximate }: { lat: number; lng: number; place: string; approximate: boolean }) {
  return (
    <>
      <LazyMap label={`Map showing ${approximate ? "the area around " : ""}${place}`} pin={{ lat, lng }} approximate={approximate} radiusKm={approximate ? 1.5 : undefined} className="mt-4 h-48 rounded-xl" />
      <p className="mt-2 text-sm text-muted-foreground">{approximate ? "Somewhere in this area. The exact spot is hidden to protect the person who reported it." : "The exact spot. Other people see only the general area."}</p>
    </>
  );
}

function Comments({ id, me }: { id: string; me: User }) {
  const query = useComments(id);
  const form = useRef<HTMLFormElement>(null);
  const add = useAction((body: string) => api(`/incidents/${id}/comments`, { method: "POST", body: { body } }), ["comments", "incidents"]);
  const remove = useAction((c: string) => api(`/comments/${c}`, { method: "DELETE" }), ["comments", "incidents"], "Comment deleted");
  return (
    <section id="comments" className="scroll-mt-20">
      <h2 className="type-heading mb-4">Comments</h2>
      <QueryState query={query} rows={2}>
        <ul className="space-y-4">
          {query.data?.map((c) => (
            <li key={c.id} className="flex gap-3">
              <div className="min-w-0 flex-1">
                <p className="text-sm"><strong>{c.author.name}</strong> <span className="text-muted-foreground">{c.author.role === "admin" && "Admin, "}{timeAgo(c.createdAt)}</span></p>
                <p className="mt-0.5 whitespace-pre-wrap break-words">{c.body}</p>
              </div>
              {(c.mine || isAdmin(me)) && <Button variant="ghost" size="icon" aria-label={`Delete comment by ${c.author.name}`} disabled={remove.isPending} onClick={() => remove.mutate(c.id)}><Trash2 /></Button>}
            </li>
          ))}
        </ul>
      </QueryState>
      {me.emailVerified && (
        <form ref={form} method="post" className="mt-5 space-y-3" onSubmit={(e) => { e.preventDefault(); add.mutate(String(new FormData(e.currentTarget).get("body")), { onSuccess: () => form.current?.reset() }); }}>
          <Field label="Add what you know" hint="Your name is shown with your comment, even on an anonymous report.">{(p) => <Textarea {...p} name="body" required maxLength={1000} rows={3} />}</Field>
          <Button type="submit" disabled={add.isPending}>Post comment</Button>
        </form>
      )}
    </section>
  );
}
