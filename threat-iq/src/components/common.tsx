"use client";

import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { Incident } from "@/lib/api";
import { timeAgo, plural } from "@/lib/labels";
import { Eye, EyeOff, Loader2, MapPin, Shield } from "lucide-react";
import Link from "next/link";
import { useId, useState } from "react";
import { SeverityMark, StatusBadge } from "./severity";

export function Logo({ href = "/" }: { href?: string }) {
  return <Link href={href} className="inline-flex items-center gap-2 text-lg font-bold tracking-tight"><Shield className="size-6 fill-primary text-primary" aria-hidden />ThreatIQ</Link>;
}

export function PageHeader({ title, children, action }: { title: string; children?: React.ReactNode; action?: React.ReactNode }) {
  return (
    <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div><h1 className="type-title">{title}</h1>{children && <p className="mt-1 max-w-[65ch] text-muted-foreground">{children}</p>}</div>
      {action}
    </div>
  );
}

export function Panel({ title, action, className, children }: { title?: string; action?: React.ReactNode; className?: string; children: React.ReactNode }) {
  return (
    <section className={cn("rounded-2xl border bg-card p-5", className)}>
      {title && <div className="mb-4 flex items-center justify-between gap-3"><h2 className="type-heading">{title}</h2>{action}</div>}
      {children}
    </section>
  );
}

type FieldProps = { label: string; hint?: string; error?: string; children: (p: { id: string; "aria-invalid"?: true; "aria-describedby"?: string }) => React.ReactNode };
export function Field({ label, hint, error, children }: FieldProps) {
  const id = useId();
  const note = error ?? hint;
  return (
    <div className="space-y-1.5">
      <label htmlFor={id} className="block text-sm font-semibold">{label}</label>
      {children({ id, "aria-invalid": error ? true : undefined, "aria-describedby": note ? `${id}-note` : undefined })}
      {note && <p id={`${id}-note`} role={error ? "alert" : undefined} className={cn("text-sm", error ? "text-destructive" : "text-muted-foreground")}>{note}</p>}
    </div>
  );
}

export function PasswordInput(props: React.ComponentProps<typeof Input>) {
  const [shown, setShown] = useState(false);
  return (
    <div className="relative">
      <Input {...props} type={shown ? "text" : "password"} className="pr-12" />
      <button type="button" onClick={() => setShown(!shown)} aria-label={shown ? "Hide password" : "Show password"} className="press absolute inset-y-0 right-0 grid w-11 place-items-center text-muted-foreground hover:text-foreground">
        {shown ? <EyeOff className="size-4.5" /> : <Eye className="size-4.5" />}
      </button>
    </div>
  );
}

export function NativeSelect({ className, ...props }: React.ComponentProps<"select">) {
  return <select {...props} className={cn("h-11 rounded-lg border border-input/60 bg-card px-3 text-base md:text-sm", className)} />;
}

export function Textarea({ className, ...props }: React.ComponentProps<"textarea">) {
  return <textarea {...props} className={cn("w-full rounded-lg border border-input/60 bg-card px-3.5 py-2.5 text-base placeholder:text-muted-foreground aria-invalid:border-destructive md:text-sm", className)} />;
}

export function SubmitButton({ pending, children, ...props }: React.ComponentProps<typeof Button> & { pending: boolean }) {
  return <Button type="submit" size="lg" {...props} disabled={pending || props.disabled}>{pending && <Loader2 className="animate-spin" aria-hidden />}{children}</Button>;
}

export function Notice({ tone = "info", children }: { tone?: "info" | "error" | "success"; children: React.ReactNode }) {
  return (
    <div role={tone === "error" ? "alert" : "status"} className={cn("rounded-xl px-4 py-3 text-sm", tone === "error" ? "bg-destructive/10 text-destructive" : tone === "success" ? "bg-success/12 text-success" : "bg-secondary text-secondary-foreground")}>
      {children}
    </div>
  );
}

/** Loading, error and empty states for a query, in one place. */
export function QueryState({ query, empty, rows = 4, children }: { query: { isPending: boolean; error: Error | null; data?: unknown; refetch: () => unknown }; empty?: React.ReactNode; rows?: number; children?: React.ReactNode }) {
  if (query.isPending) {
    return <div role="status" aria-label="Loading" className="space-y-3">{Array.from({ length: rows }, (_, i) => <div key={i} className="h-16 animate-pulse rounded-xl bg-muted" />)}</div>;
  }
  if (query.error && query.data === undefined) {
    return <div className="py-8 text-center"><p role="alert" className="mb-3 text-muted-foreground">{query.error.message}</p><Button variant="outline" onClick={() => query.refetch()}>Try again</Button></div>;
  }
  return empty ? <div className="py-10 text-center text-muted-foreground">{empty}</div> : children;
}

export function IncidentRow({ incident: i }: { incident: Incident }) {
  return (
    <Link href={`/threat/${i.id}`} className="press flex gap-3.5 rounded-xl p-3.5 hover:bg-muted">
      <SeverityMark severity={i.severity} className="mt-0.5 size-5" />
      <span className="sr-only">{i.severity} severity.</span>
      <div className="min-w-0 flex-1">
        <div className="flex items-start justify-between gap-3">
          <h3 className="font-semibold leading-snug">{i.title}</h3>
          <time dateTime={i.createdAt} suppressHydrationWarning className="shrink-0 text-sm text-muted-foreground">{timeAgo(i.createdAt)}</time>
        </div>
        <p className="mt-0.5 flex items-center gap-1 text-sm text-muted-foreground"><MapPin className="size-3.5 shrink-0" aria-hidden /><span className="truncate">{i.location}</span></p>
        <div className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
          <StatusBadge status={i.status} />
          {i.confirmations > 0 && <span>{plural(i.confirmations, "confirmation")}</span>}
          {i.comments > 0 && <span>{plural(i.comments, "comment")}</span>}
        </div>
      </div>
    </Link>
  );
}

export function Meter({ value, label }: { value: number; label: string }) {
  return (
    <div role="meter" aria-valuenow={value} aria-valuemin={0} aria-valuemax={100} aria-label={label} className="h-2 overflow-hidden rounded-full bg-muted">
      <div className="h-full origin-left rounded-full bg-primary transition-transform duration-300 ease-out" style={{ transform: `scaleX(${value / 100})` }} />
    </div>
  );
}

/** A row of choices where one is always on. */
export function Segmented<T extends string>({ label, value, options, onChange }: { label: string; value: T; options: { value: T; label: string }[]; onChange: (v: T) => void }) {
  const name = useId();
  return (
    <fieldset className="inline-flex rounded-lg bg-secondary p-1">
      <legend className="sr-only">{label}</legend>
      {options.map((o) => (
        <label key={o.value} className="press cursor-pointer rounded-md px-3 py-1.5 text-sm font-semibold text-muted-foreground has-checked:bg-card has-checked:text-foreground has-checked:shadow-sm has-focus-visible:outline-2 has-focus-visible:outline-ring">
          <input type="radio" name={name} className="sr-only" checked={value === o.value} onChange={() => onChange(o.value)} />{o.label}
        </label>
      ))}
    </fieldset>
  );
}
