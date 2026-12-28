"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, type Severity } from "@/lib/api";
import { SEVERITIES, severityHint, severityLabel } from "@/lib/labels";
import { useAction, useOfficial } from "@/lib/queries";
import { useForm } from "@/lib/use-form";
import { Field, NativeSelect, Notice, Panel, QueryState, SubmitButton, Textarea } from "./common";
import { OfficialAlert } from "./official-alert";

function Decide({ id, live }: { id: string; live?: boolean }) {
  const decide = useAction((status: string) => api(`/admin/updates/${id}`, { method: "POST", body: { status } }), ["official", "audit"]);
  return (
    <div className="mt-4 flex gap-2">
      {!live && <Button size="sm" disabled={decide.isPending} onClick={() => decide.mutate("published")}>Publish</Button>}
      <Button size="sm" variant="outline" disabled={decide.isPending} onClick={() => decide.mutate("dismissed")}>{live ? "Take down" : "Dismiss"}</Button>
    </div>
  );
}

export function OfficialAdmin() {
  const waiting = useOfficial(true);
  const live = useOfficial();
  const [writing, setWriting] = useState(false);
  return (
    <div className="max-w-3xl space-y-8">
      {writing ? <PostForm onDone={() => setWriting(false)} /> : <Button onClick={() => setWriting(true)}>Post an official alert</Button>}
      <section>
        <h2 className="type-heading mb-1">Waiting for you</h2>
        <p className="mb-3 text-sm text-muted-foreground">Agency websites do get hacked. Open the original and check it before you publish.</p>
        <QueryState query={waiting} rows={2} empty={waiting.data?.updates.length === 0 && "No agency news to check."}>
          <ul className="space-y-4">{waiting.data?.updates.map((u) => <OfficialAlert key={u.id} update={u} sources={waiting.data.sources}><Decide id={u.id} /></OfficialAlert>)}</ul>
        </QueryState>
      </section>
      <section>
        <h2 className="type-heading mb-3">Published</h2>
        <QueryState query={live} rows={2} empty={live.data?.updates.length === 0 && "Nothing published yet."}>
          <ul className="space-y-4">{live.data?.updates.map((u) => <OfficialAlert key={u.id} update={u} sources={live.data.sources}><Decide id={u.id} live /></OfficialAlert>)}</ul>
        </QueryState>
      </section>
    </div>
  );
}

function PostForm({ onDone }: { onDone: () => void }) {
  const client = useQueryClient();
  const sources = useOfficial().data?.sources ?? [];
  const [severity, setSeverity] = useState<Severity>("medium");
  const serious = severity === "high" || severity === "critical";
  const form = useForm(async (d) => {
    await api("/admin/updates", { method: "POST", body: { ...d, hours: Number(d.hours), everyone: serious && d.everyone === "on" } });
    await client.invalidateQueries({ queryKey: ["official"] });
    toast.success("Alert published");
    onDone();
  });
  const f = form.fields;
  return (
    <Panel title="Post an official alert">
      <form {...form.bind} noValidate className="space-y-5">
        {form.message && <Notice tone="error">{form.message}</Notice>}
        <Field label="Issued by" error={f.source}>{(p) => <NativeSelect {...p} name="source" defaultValue="police" className="w-full">{sources.map((s) => <option key={s.key} value={s.key}>{s.name}</option>)}</NativeSelect>}</Field>
        <Field label="Link to the official page" error={f.url} hint="Must be a government page ending in .gov.ng or .mil.ng.">{(p) => <Input {...p} name="url" type="url" placeholder="https://" />}</Field>
        <Field label="Title" error={f.title}>{(p) => <Input {...p} name="title" maxLength={200} />}</Field>
        <Field label="What they said" error={f.summary}>{(p) => <Textarea {...p} name="summary" rows={3} maxLength={1000} />}</Field>
        <Field label="What people should do (optional)" error={f.instruction}>{(p) => <Textarea {...p} name="instruction" rows={2} maxLength={1000} />}</Field>
        <Field label="Area (optional)" error={f.area}>{(p) => <Input {...p} name="area" maxLength={300} />}</Field>
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label="Severity" error={f.severity} hint={severityHint[severity]}>{(p) => <NativeSelect {...p} name="severity" value={severity} onChange={(e) => setSeverity(e.target.value as Severity)} className="w-full">{[...SEVERITIES].reverse().map((s) => <option key={s} value={s}>{severityLabel[s]}</option>)}</NativeSelect>}</Field>
          <Field label="In force for" error={f.hours}>{(p) => <NativeSelect {...p} name="hours" defaultValue="24" className="w-full"><option value="6">6 hours</option><option value="24">1 day</option><option value="72">3 days</option><option value="168">1 week</option><option value="720">30 days</option></NativeSelect>}</Field>
        </div>
        {serious && <label className="flex items-center gap-2.5 py-1"><input type="checkbox" name="everyone" className="size-4.5 accent-primary" />Notify everyone on ThreatIQ</label>}
        {f.everyone && <Notice tone="error">{f.everyone}</Notice>}
        <div className="flex gap-2"><SubmitButton size="default" pending={form.pending}>Publish alert</SubmitButton><Button type="button" variant="ghost" onClick={onDone}>Cancel</Button></div>
      </form>
    </Panel>
  );
}
