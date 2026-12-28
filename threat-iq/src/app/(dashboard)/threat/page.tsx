"use client";

import { Plus, Search } from "lucide-react";
import Link from "next/link";
import { useDeferredValue, useState } from "react";
import { IncidentRow, NativeSelect, PageHeader, QueryState } from "@/components/common";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { CATEGORIES, categoryLabel, plural, SEVERITIES, severityLabel } from "@/lib/labels";
import { isAdmin } from "@/lib/api";
import { useIncidents, useMe } from "@/lib/queries";

const START = { search: "", severity: "", category: "", status: "", sort: "newest", mine: "" };

export default function IncidentsPage() {
  const [filter, setFilter] = useState(START);
  const admin = isAdmin(useMe().data);
  const [page, setPage] = useState(1);
  const search = useDeferredValue(filter.search);
  const query = useIncidents({ ...filter, search, page: String(page), limit: "20" });
  const set = (change: Partial<typeof START>) => { setFilter({ ...filter, ...change }); setPage(1); };
  const filtered = Object.entries(filter).some(([k, v]) => k !== "sort" && v);
  const { incidents = [], pagination } = query.data ?? {};
  return (
    <>
      <PageHeader title="Incidents" action={<Button asChild className="hidden md:inline-flex"><Link href="/threat/report"><Plus />Report incident</Link></Button>}>
        Unverified reports haven&apos;t been checked by an admin yet.
      </PageHeader>
      <div className="mb-4 grid grid-cols-2 gap-2 lg:flex">
        <div className="relative col-span-2 lg:flex-1">
          <Search className="absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
          <Input type="search" aria-label="Search incidents" placeholder="Search by title, details or place" value={filter.search} onChange={(e) => set({ search: e.target.value })} className="pl-10" />
        </div>
        <NativeSelect aria-label="Severity" value={filter.severity} onChange={(e) => set({ severity: e.target.value })}><option value="">Any severity</option>{SEVERITIES.map((s) => <option key={s} value={s}>{severityLabel[s]}</option>)}</NativeSelect>
        <NativeSelect aria-label="Type" value={filter.category} onChange={(e) => set({ category: e.target.value })}><option value="">Any type</option>{CATEGORIES.map((c) => <option key={c} value={c}>{categoryLabel[c]}</option>)}</NativeSelect>
        <NativeSelect aria-label="Status" value={filter.mine ? "mine" : filter.status} onChange={(e) => set(e.target.value === "mine" ? { mine: "true", status: "" } : { mine: "", status: e.target.value })}>
          <option value="">Any status</option><option value="pending">Unverified</option><option value="verified">Verified</option><option value="resolved">Resolved</option>{admin && <option value="rejected">Rejected</option>}<option value="mine">My reports</option>
        </NativeSelect>
        <NativeSelect aria-label="Sort by" value={filter.sort} onChange={(e) => set({ sort: e.target.value })}><option value="newest">Newest first</option><option value="severity">Most severe first</option><option value="oldest">Oldest first</option></NativeSelect>
      </div>
      <QueryState query={query} rows={6} empty={query.data && incidents.length === 0 && (filtered ? <><p className="mb-3">No incidents match these filters.</p><Button variant="outline" onClick={() => set(START)}>Clear filters</Button></> : "No incidents have been reported yet.")}>
        <p role="status" className="mb-2 text-sm text-muted-foreground">{plural(pagination?.total ?? 0, "incident")}</p>
        <div className={`divide-y rounded-2xl border bg-card p-1.5 transition-opacity ${query.isPlaceholderData ? "opacity-60" : ""}`}>{incidents.map((i) => <IncidentRow key={i.id} incident={i} />)}</div>
        {pagination && pagination.totalPages > 1 && (
          <nav aria-label="Pages" className="mt-5 flex items-center justify-between">
            <Button variant="outline" disabled={page <= 1} onClick={() => setPage(page - 1)}>Previous</Button>
            <span className="text-sm text-muted-foreground">Page {page} of {pagination.totalPages}</span>
            <Button variant="outline" disabled={page >= pagination.totalPages} onClick={() => setPage(page + 1)}>Next</Button>
          </nav>
        )}
      </QueryState>
    </>
  );
}
