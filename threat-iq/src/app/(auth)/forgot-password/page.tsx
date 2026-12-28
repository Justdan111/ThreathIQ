"use client";

import Link from "next/link";
import { useState } from "react";
import { Field, Notice, SubmitButton } from "@/components/common";
import { Input } from "@/components/ui/input";
import { api } from "@/lib/api";
import { useForm } from "@/lib/use-form";

export default function ForgotPasswordPage() {
  const [sent, setSent] = useState(false);
  const form = useForm(async (d) => { await api("/auth/forgot-password", { method: "POST", body: d }); setSent(true); });
  return (
    <>
      <h1 className="type-title mb-2">Reset your password</h1>
      {sent ? (
        <p className="text-muted-foreground">If that email has an account, a link is on its way. It works for 30 minutes.</p>
      ) : (
        <form {...form.bind} className="space-y-5">
          <p className="text-muted-foreground">We&apos;ll email you a link to choose a new one.</p>
          {form.message && <Notice tone="error">{form.message}</Notice>}
          <Field label="Email">{(p) => <Input {...p} name="email" type="email" autoComplete="email" required />}</Field>
          <SubmitButton pending={form.pending} className="w-full">Email me a link</SubmitButton>
        </form>
      )}
      <p className="mt-6"><Link href="/login" className="font-semibold text-primary hover:underline">Back to sign in</Link></p>
    </>
  );
}
