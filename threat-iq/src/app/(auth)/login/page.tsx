"use client";

import { useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { use, useState } from "react";
import { Field, Notice, PasswordInput, SubmitButton } from "@/components/common";
import { CodeInput } from "@/components/two-step";
import { Input } from "@/components/ui/input";
import { api, ApiError } from "@/lib/api";
import { safePath } from "@/lib/labels";
import { useForm } from "@/lib/use-form";

export default function LoginPage({ searchParams }: { searchParams: Promise<{ next?: string; reset?: string }> }) {
  const { next, reset } = use(searchParams);
  const router = useRouter();
  const client = useQueryClient();
  const [needsCode, setNeedsCode] = useState(false);
  const form = useForm(async (d) => {
    try {
      await api("/auth/login", { method: "POST", body: { email: d.email, password: d.password, code: d.code ?? "", remember: d.remember === "on" } });
    } catch (e) {
      if (!(e instanceof ApiError && e.code === "TWO_STEP_REQUIRED")) throw e;
      return setNeedsCode(true);
    }
    client.clear();
    router.push(safePath(next));
  });
  return (
    <>
      <h1 className="type-title mb-6">Sign in</h1>
      <form {...form.bind} className="space-y-5">
        {reset && !form.message && <Notice tone="success">Your password has been changed. Sign in with the new one.</Notice>}
        {form.message && <Notice tone="error">{form.message}</Notice>}
        <Field label="Email">{(p) => <Input {...p} name="email" type="email" autoComplete="email" required />}</Field>
        <Field label="Password">{(p) => <PasswordInput {...p} name="password" autoComplete="current-password" required />}</Field>
        {needsCode && <Field label="Two-step code" error={form.fields.code} hint="From your authenticator app, or a recovery code.">{(p) => <CodeInput {...p} autoFocus />}</Field>}
        <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
          <label className="flex items-center gap-2 py-1"><input type="checkbox" name="remember" className="size-4.5 accent-primary" />Keep me signed in for 30 days</label>
          <Link href="/forgot-password" className="font-semibold text-primary hover:underline">Forgot password?</Link>
        </div>
        <SubmitButton pending={form.pending} className="w-full">Sign in</SubmitButton>
      </form>
      <p className="mt-6 text-center text-muted-foreground">New here? <Link href="/register" className="font-semibold text-primary hover:underline">Create an account</Link></p>
    </>
  );
}
