"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ImagePlus, X } from "lucide-react";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { Field, IncidentRow, NativeSelect, Notice, PageHeader, Panel, SubmitButton, Textarea } from "@/components/common";
import { LocationPicker } from "@/components/location-picker";
import type { Point } from "@/components/map-view";
import { SeverityMark } from "@/components/severity";
import { Input } from "@/components/ui/input";
import { api, type Incident } from "@/lib/api";
import { CATEGORIES, categoryLabel, RETENTION_DAYS, severityHint, severityLabel } from "@/lib/labels";
import { preparePhoto } from "@/lib/photos";
import { useMe } from "@/lib/queries";
import { useForm } from "@/lib/use-form";

type Photo = { blob: Blob; url: string };

export default function ReportPage() {
  const router = useRouter();
  const client = useQueryClient();
  const me = useMe().data;
  const [category, setCategory] = useState("");
  const [pin, setPin] = useState<Point | null>(null);
  const [photos, setPhotos] = useState<Photo[]>([]);
  const held = useRef<Photo[]>([]);
  useEffect(() => { held.current = photos; }, [photos]);
  useEffect(() => () => held.current.forEach((p) => URL.revokeObjectURL(p.url)), []);

  const similar = useQuery({
    queryKey: ["incidents", "nearby", category, pin],
    queryFn: () => api<Incident[]>(`/incidents/nearby?category=${category}&lat=${pin!.lat}&lng=${pin!.lng}`),
    enabled: Boolean(category && pin),
  });

  const addPhotos = async (files: FileList | null) => {
    const room = 6 - photos.length;
    const chosen = Array.from(files ?? []);
    if (chosen.length > room) toast.error("You can add up to 6 photos.");
    for (const file of chosen.slice(0, room)) {
      try {
        const blob = await preparePhoto(file);
        setPhotos((p) => [...p, { blob, url: URL.createObjectURL(blob) }]);
      } catch { toast.error(`${file.name} couldn't be read. Try a JPEG or PNG.`); }
    }
  };

  const form = useForm(async (d) => {
    const body = new FormData();
    body.set("report", JSON.stringify({ category: d.category, title: d.title, description: d.description, location: d.location, severity: d.severity, anonymous: d.anonymous === "on", lat: pin?.lat, lng: pin?.lng }));
    photos.forEach((p, n) => body.append("evidence", p.blob, `photo-${n + 1}.jpg`));
    const made = await api<Incident>("/incidents", { method: "POST", form: body });
    await client.invalidateQueries({ queryKey: ["incidents"] });
    toast.success("Incident reported");
    router.push(`/threat/${made.id}`);
  });
  const f = form.fields;

  if (me && !me.emailVerified) return <><PageHeader title="Report an incident" /><p className="text-muted-foreground">Verify your email first, using the link we sent you. It keeps false reports down.</p></>;
  return (
    <div className="mx-auto max-w-2xl">
      <PageHeader title="Report an incident">If anyone is in danger, call 112 first.</PageHeader>
      <form {...form.bind} noValidate className="space-y-6">
        <Panel title="What happened" className="space-y-5">
          <Field label="Type" error={f.category}>{(p) => (
            <NativeSelect {...p} name="category" value={category} onChange={(e) => setCategory(e.target.value)} className="w-full"><option value="" disabled>Choose a type</option>{CATEGORIES.map((c) => <option key={c} value={c}>{categoryLabel[c]}</option>)}</NativeSelect>
          )}</Field>
          <Field label="Title" error={f.title}>{(p) => <Input {...p} name="title" maxLength={120} placeholder="Two-car crash blocking the junction" />}</Field>
          <Field label="Details" error={f.description} hint="What you saw, when, and whether it's still going on. Leave out names of people you suspect.">{(p) => <Textarea {...p} name="description" rows={5} maxLength={5000} />}</Field>
          <fieldset>
            <legend className="mb-2 text-sm font-semibold">How serious is it?</legend>
            <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
              {(["low", "medium", "high", "critical"] as const).map((s) => (
                <label key={s} className="press flex cursor-pointer flex-col gap-1.5 rounded-xl border p-3 has-checked:border-primary has-checked:bg-primary/8 has-focus-visible:outline-2">
                  <input type="radio" name="severity" value={s} defaultChecked={s === "medium"} className="sr-only" />
                  <SeverityMark severity={s} className="size-6" /><span className="text-sm font-semibold">{severityLabel[s]}</span><span className="text-sm leading-snug text-muted-foreground">{severityHint[s]}</span>
                </label>
              ))}
            </div>
          </fieldset>
        </Panel>

        <Panel title="Where" className="space-y-5">
          <Field label="Place" error={f.location} hint="A street, junction or landmark people will know.">{(p) => <Input {...p} name="location" maxLength={200} placeholder="Wuse Market, Abuja" />}</Field>
          <LocationPicker value={pin} onChange={setPin} />
          <p className="text-sm text-muted-foreground">A pin is optional, but people nearby only get alerts for reports that have one. Other people see only the general area, not the exact spot. The place name above is shown as you write it, so don&apos;t use your own address.</p>
        </Panel>

        {!!similar.data?.length && (
          <Panel title="Has this already been reported?">
            <p className="text-sm text-muted-foreground">If it&apos;s one of these, confirming it helps more than a second report.</p>
            <div className="-mx-3 mt-2">{similar.data.map((i) => <IncidentRow key={i.id} incident={i} />)}</div>
          </Panel>
        )}

        <Panel title="Photos (optional)" className="space-y-3">
          <p className="text-sm text-muted-foreground">Only take photos if it&apos;s safe. We remove the hidden location and device details, and delete photos after {RETENTION_DAYS} days.</p>
          <ul className="grid grid-cols-3 gap-3 sm:grid-cols-4">
            {photos.map((p, n) => (
              <li key={p.url} className="relative">
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img src={p.url} alt={`Photo ${n + 1}`} className="aspect-square w-full rounded-xl object-cover" />
                <button type="button" aria-label={`Remove photo ${n + 1}`} onClick={() => { URL.revokeObjectURL(p.url); setPhotos(photos.filter((x) => x !== p)); }} className="press absolute right-1.5 top-1.5 grid size-8 place-items-center rounded-full bg-black/70 text-white"><X className="size-4" /></button>
              </li>
            ))}
            {photos.length < 6 && (
              <li><label className="press grid aspect-square cursor-pointer place-items-center rounded-xl border-2 border-dashed border-input/60 text-muted-foreground hover:bg-muted has-focus-visible:outline-2">
                <span className="flex flex-col items-center gap-1 text-sm font-semibold"><ImagePlus className="size-6" aria-hidden />Add</span>
                <input type="file" accept="image/*" multiple className="sr-only" aria-label="Add photos" onChange={(e) => { void addPhotos(e.target.files); e.target.value = ""; }} />
              </label></li>
            )}
          </ul>
          {f.evidence && <p role="alert" className="text-sm text-destructive">{f.evidence}</p>}
        </Panel>

        <label className="flex cursor-pointer gap-3 rounded-2xl border bg-card p-5">
          <input type="checkbox" name="anonymous" defaultChecked className="mt-0.5 size-5 shrink-0 accent-primary" />
          <span><span className="block font-semibold">Keep my name off this report</span><span className="text-sm text-muted-foreground">Other people won&apos;t see who reported it. Admins can look it up if they need to, and each look is recorded. After {RETENTION_DAYS} days we delete the link to you.</span></span>
        </label>
        {form.message && <Notice tone="error">{form.message}</Notice>}
        <SubmitButton pending={form.pending} className="w-full">Report incident</SubmitButton>
      </form>
    </div>
  );
}
