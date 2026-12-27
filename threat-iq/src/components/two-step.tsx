"use client";

import { useQueryClient } from "@tanstack/react-query";
import { QRCodeSVG } from "qrcode.react";
import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, type User } from "@/lib/api";
import { useForm } from "@/lib/use-form";
import { Field, Notice, Panel, PasswordInput, SubmitButton } from "./common";

type Step = { name: "idle" } | { name: "password" } | { name: "scan"; key: string; link: string } | { name: "codes"; codes: string[] };

export function CodeInput(props: React.ComponentProps<typeof Input>) {
  return <Input {...props} name="code" autoComplete="one-time-code" autoCapitalize="characters" spellCheck={false} required maxLength={24} />;
}

export function TwoStep({ me }: { me: User }) {
  const [step, setStep] = useState<Step>({ name: "idle" });
  const client = useQueryClient();
  const refresh = () => client.invalidateQueries({ queryKey: ["me"] });
  const start = useForm(async (d) => setStep({ name: "scan", ...(await api<{ key: string; link: string }>("/me/two-step", { method: "POST", body: d })) }));
  const confirm = useForm(async (d) => {
    const done = await api<{ recoveryCodes: string[] }>("/me/two-step/enable", { method: "POST", body: d });
    setStep({ name: "codes", codes: done.recoveryCodes });
    await refresh();
  });
  const stop = useForm(async (d) => {
    await api("/me/two-step/disable", { method: "POST", body: d });
    await refresh();
    setStep({ name: "idle" });
    toast.success("Two-step sign-in is off");
  });
  const cancel = <Button type="button" variant="ghost" onClick={() => setStep({ name: "idle" })}>Cancel</Button>;
  return (
    <Panel title="Two-step sign-in">
      <div id="two-step" className="scroll-mt-24 space-y-4">
        {step.name === "idle" && (
          <>
            <p className="text-sm text-muted-foreground">{me.twoStep ? "On. Signing in needs your password and a code from your authenticator app." : "Ask for a code from an app on your phone as well as your password, so a stolen password isn't enough."}</p>
            <Button variant="outline" onClick={() => setStep({ name: "password" })}>{me.twoStep ? "Turn off…" : "Turn on"}</Button>
          </>
        )}
        {step.name === "password" && (me.twoStep ? (
          <form key="off" {...stop.bind} className="space-y-4">
            {stop.message && <Notice tone="error">{stop.message}</Notice>}
            <Field label="Password" error={stop.fields.password}>{(p) => <PasswordInput {...p} name="password" autoComplete="current-password" required />}</Field>
            <Field label="Code" error={stop.fields.code} hint="From your app, or one of your recovery codes.">{(p) => <CodeInput {...p} />}</Field>
            <div className="flex gap-2"><SubmitButton size="default" variant="destructive" pending={stop.pending}>Turn off</SubmitButton>{cancel}</div>
          </form>
        ) : (
          <form key="on" {...start.bind} className="space-y-4">
            {start.message && <Notice tone="error">{start.message}</Notice>}
            <Field label="Enter your password to start" error={start.fields.password}>{(p) => <PasswordInput {...p} name="password" autoComplete="current-password" required />}</Field>
            <div className="flex gap-2"><SubmitButton size="default" pending={start.pending}>Continue</SubmitButton>{cancel}</div>
          </form>
        ))}
        {step.name === "scan" && (
          <form key="scan" {...confirm.bind} className="space-y-4">
            {confirm.message && <Notice tone="error">{confirm.message}</Notice>}
            <p className="text-sm">Scan this with an authenticator app such as Google Authenticator, or <a href={step.link} className="font-semibold text-primary hover:underline">open it on this phone</a>.</p>
            <div className="w-fit rounded-xl bg-white p-3"><QRCodeSVG value={step.link} size={168} title="Setup code for your authenticator app" /></div>
            <p className="text-sm text-muted-foreground">Can&apos;t scan? Type this key: <code className="break-all text-foreground">{step.key}</code></p>
            <Field label="Code from the app" error={confirm.fields.code}>{(p) => <CodeInput {...p} inputMode="numeric" />}</Field>
            <div className="flex gap-2"><SubmitButton size="default" pending={confirm.pending}>Turn on</SubmitButton>{cancel}</div>
          </form>
        )}
        {step.name === "codes" && (
          <>
            <Notice tone="success">Two-step sign-in is on, and other devices are signed out.</Notice>
            <p className="text-sm">Save these recovery codes somewhere safe. Each works once if you lose your phone. They won&apos;t be shown again.</p>
            <ul className="grid gap-x-6 gap-y-1 rounded-xl bg-muted p-4 font-mono text-sm sm:grid-cols-2">{step.codes.map((c) => <li key={c}>{c}</li>)}</ul>
            <div className="flex gap-2">
              <Button variant="outline" onClick={() => navigator.clipboard.writeText(step.codes.join("\n")).then(() => toast.success("Codes copied"), () => toast.error("Couldn't copy. Select them instead."))}>Copy codes</Button>
              <Button onClick={() => setStep({ name: "idle" })}>I&apos;ve saved them</Button>
            </div>
          </>
        )}
      </div>
    </Panel>
  );
}
