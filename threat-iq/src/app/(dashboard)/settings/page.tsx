"use client";

import { useQueryClient } from "@tanstack/react-query";
import { Trash2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { toast } from "sonner";
import { Field, NativeSelect, Notice, PageHeader, Panel, PasswordInput, QueryState, SubmitButton } from "@/components/common";
import { TwoStep } from "@/components/two-step";
import { LocationPicker } from "@/components/location-picker";
import type { Point } from "@/components/map-view";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, ApiError, type User } from "@/lib/api";
import { plural, SEVERITIES, severityLabel } from "@/lib/labels";
import { useAction, useAreas, useMe } from "@/lib/queries";
import { useForm } from "@/lib/use-form";

export default function SettingsPage() {
  const me = useMe().data;
  if (!me) return null;
  return (
    <div className="mx-auto max-w-2xl space-y-6">
      <PageHeader title="Settings" />
      <Profile me={me} /><Areas /><Password /><TwoStep me={me} /><DeleteAccount />
    </div>
  );
}

function Profile({ me }: { me: User }) {
  const client = useQueryClient();
  const form = useForm(async (d) => {
    client.setQueryData(["me"], await api<User>("/me", { method: "PATCH", body: d }));
    toast.success("Profile saved");
  });
  return (
    <Panel title="Profile">
      <form {...form.bind} className="space-y-5">
        {form.message && <Notice tone="error">{form.message}</Notice>}
        <Field label="Full name" error={form.fields.name}>{(p) => <Input {...p} name="name" defaultValue={me.name} autoComplete="name" />}</Field>
        <Field label="Community or organization" error={form.fields.organization}>{(p) => <Input {...p} name="organization" defaultValue={me.organization} />}</Field>
        <Field label="Phone (optional)" error={form.fields.phone} hint="Never shown to other people.">{(p) => <Input {...p} name="phone" type="tel" defaultValue={me.phone} autoComplete="tel" />}</Field>
        <p className="text-sm text-muted-foreground">Signed in as {me.email}.</p>
        <SubmitButton size="default" pending={form.pending}>Save profile</SubmitButton>
      </form>
    </Panel>
  );
}

function Areas() {
  const query = useAreas();
  const [adding, setAdding] = useState(false);
  const [pin, setPin] = useState<Point | null>(null);
  const [radius, setRadius] = useState(5);
  const client = useQueryClient();
  const remove = useAction((id: string) => api(`/alert-areas/${id}`, { method: "DELETE" }), ["areas"], "Area removed");
  const form = useForm(async (d) => {
    if (!pin) throw new ApiError("Tap the map to choose the centre of the area.", 422);
    await api("/alert-areas", { method: "POST", body: { label: d.label, minSeverity: d.minSeverity, radiusKm: radius, ...pin } });
    await client.invalidateQueries({ queryKey: ["areas"] });
    toast.success("Area saved");
    setAdding(false);
    setPin(null);
  });
  return (
    <Panel title="Areas you follow" action={!adding && <Button size="sm" variant="outline" onClick={() => setAdding(true)}>Add area</Button>}>
      <div id="areas" className="scroll-mt-24 space-y-4">
        <p className="text-sm text-muted-foreground">You get a notification when an admin verifies an incident in one of these areas, or a weather warning covers it. Only you can see them.</p>
        <QueryState query={query} rows={1}>
          <ul className="divide-y">
            {query.data?.map((a) => (
              <li key={a.id} className="flex items-center justify-between gap-3 py-2.5">
                <div><p className="font-semibold">{a.label}</p><p className="text-sm text-muted-foreground">Within {a.radiusKm} km, {severityLabel[a.minSeverity].toLowerCase()} severity and above</p></div>
                <Button variant="ghost" size="icon" aria-label={`Stop following ${a.label}`} disabled={remove.isPending} onClick={() => remove.mutate(a.id)}><Trash2 /></Button>
              </li>
            ))}
          </ul>
        </QueryState>
        {adding && (
          <form {...form.bind} className="space-y-5 border-t pt-5">
            {form.message && <Notice tone="error">{form.message}</Notice>}
            <LocationPicker value={pin} onChange={setPin} radiusKm={radius} />
            <Field label={`Radius: ${plural(radius, "kilometre")}`}>{(p) => <input {...p} type="range" min={1} max={50} value={radius} onChange={(e) => setRadius(Number(e.target.value))} className="h-8 w-full accent-primary" />}</Field>
            <Field label="Name" error={form.fields.label}>{(p) => <Input {...p} name="label" placeholder="Home" maxLength={60} />}</Field>
            <Field label="Tell me about">{(p) => <NativeSelect {...p} name="minSeverity" defaultValue="medium" className="w-full">{[...SEVERITIES].reverse().map((s) => <option key={s} value={s}>{s === "low" ? "Everything" : s === "critical" ? "Critical only" : `${severityLabel[s]} and above`}</option>)}</NativeSelect>}</Field>
            <div className="flex gap-2"><SubmitButton size="default" pending={form.pending}>Save area</SubmitButton><Button type="button" variant="ghost" onClick={() => setAdding(false)}>Cancel</Button></div>
          </form>
        )}
      </div>
    </Panel>
  );
}

function Password() {
  const [version, setVersion] = useState(0); // remounting clears the fields
  const form = useForm(async (d) => {
    if (d.newPassword !== d.confirm) throw new ApiError("", 422, "", { confirm: "The passwords don't match." });
    await api("/me/password", { method: "POST", body: { currentPassword: d.currentPassword, newPassword: d.newPassword } });
    toast.success("Password changed. Other devices are signed out.");
    setVersion((v) => v + 1);
  });
  const f = form.fields;
  return (
    <Panel title="Password">
      <form key={version} {...form.bind} className="space-y-5">
        {form.message && <Notice tone="error">{form.message}</Notice>}
        <Field label="Current password" error={f.currentPassword}>{(p) => <PasswordInput {...p} name="currentPassword" autoComplete="current-password" required />}</Field>
        <Field label="New password" error={f.newPassword} hint="At least 12 characters, with an uppercase letter, a number and a symbol.">{(p) => <PasswordInput {...p} name="newPassword" autoComplete="new-password" required />}</Field>
        <Field label="Repeat new password" error={f.confirm}>{(p) => <PasswordInput {...p} name="confirm" autoComplete="new-password" required />}</Field>
        <SubmitButton size="default" pending={form.pending}>Change password</SubmitButton>
      </form>
    </Panel>
  );
}

function DeleteAccount() {
  const [open, setOpen] = useState(false);
  const router = useRouter();
  const client = useQueryClient();
  const form = useForm(async (d) => {
    await api("/me", { method: "DELETE", body: d });
    router.push("/");
    client.clear();
  });
  return (
    <Panel title="Delete account">
      <p className="mb-4 text-sm text-muted-foreground">This removes your profile, comments, confirmations and areas for good. Incidents you reported stay, without your name.</p>
      {open ? (
        <form {...form.bind} className="space-y-4">
          {form.message && <Notice tone="error">{form.message}</Notice>}
          <Field label="Enter your password to confirm" error={form.fields.password}>{(p) => <PasswordInput {...p} name="password" autoComplete="current-password" required />}</Field>
          <div className="flex gap-2"><SubmitButton size="default" variant="destructive" pending={form.pending}>Delete my account</SubmitButton><Button type="button" variant="ghost" onClick={() => setOpen(false)}>Cancel</Button></div>
        </form>
      ) : <Button variant="outline" onClick={() => setOpen(true)}>Delete account…</Button>}
    </Panel>
  );
}
