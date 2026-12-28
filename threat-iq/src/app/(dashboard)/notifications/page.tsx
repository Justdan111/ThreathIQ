"use client";

import Link from "next/link";
import { PageHeader, QueryState } from "@/components/common";
import { Button } from "@/components/ui/button";
import { api, type Notice } from "@/lib/api";
import { timeAgo } from "@/lib/labels";
import { useAction, useNotices } from "@/lib/queries";

export default function NotificationsPage() {
  const query = useNotices();
  const read = useAction((id: string) => api("/notifications/read", { method: "POST", body: { id } }), ["notices"]);
  const list = query.data?.notifications ?? [];
  const row = (n: Notice) => (
    <>
      <span aria-hidden className={`mt-2 size-2 shrink-0 rounded-full ${n.readAt ? "" : "bg-primary"}`} />
      <span className="min-w-0 flex-1"><span className={`block ${n.readAt ? "" : "font-semibold"}`}>{!n.readAt && <span className="sr-only">Unread: </span>}{n.title}</span><span className="line-clamp-2 text-sm text-muted-foreground">{n.body}</span></span>
      <span className="shrink-0 text-sm text-muted-foreground">{timeAgo(n.createdAt)}</span>
    </>
  );
  return (
    <div className="mx-auto max-w-2xl">
      <PageHeader title="Notifications" action={!!query.data?.unread && <Button variant="outline" disabled={read.isPending} onClick={() => read.mutate("")}>Mark all as read</Button>} />
      <QueryState query={query} empty={query.data && list.length === 0 && <>Nothing yet. <Link href="/settings#areas" className="font-semibold text-primary hover:underline">Choose areas to follow</Link> and you&apos;ll hear about verified incidents there.</>}>
        <ul className="divide-y rounded-2xl border bg-card p-1.5">
          {list.map((n) => (
            <li key={n.id}>{n.incidentId || n.updateId
              ? <Link href={n.incidentId ? `/threat/${n.incidentId}` : "/alerts"} onClick={() => !n.readAt && read.mutate(n.id)} className="press flex gap-3 rounded-xl p-3.5 hover:bg-muted">{row(n)}</Link>
              : <div className="flex gap-3 p-3.5">{row(n)}</div>}</li>
          ))}
        </ul>
      </QueryState>
    </div>
  );
}
