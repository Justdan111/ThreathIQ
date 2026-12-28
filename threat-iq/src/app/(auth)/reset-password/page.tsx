"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { use } from "react";
import { Field, Notice, PasswordInput, SubmitButton } from "@/components/common";
import { api, ApiError } from "@/lib/api";
import { useForm } from "@/lib/use-form";

export default function ResetPasswordPage({ searchParams }: { searchParams: Promise<{ token?: string }> }) {
  const { token } = use(searchParams);
  const router = useRouter();
  const form = useForm(async (d) => {
    if (d.newPassword !== d.confirm) throw new ApiError("", 422, "", { confirm: "The passwords don't match." });
    await api("/auth/reset-password", { method: "POST", body: { token, newPassword: d.newPassword } });
    router.push("/login?reset=1");
  });
  return (
    <>
      <h1 className="type-title mb-6">Choose a new password</h1>
      {token ? (
        <form {...form.bind} className="space-y-5">
          {form.message && <Notice tone="error">{form.message} <Link href="/forgot-password" className="font-semibold underline">Get a new link</Link></Notice>}
          <Field label="New password" error={form.fields.newPassword} hint="At least 12 characters, with an uppercase letter, a number and a symbol.">{(p) => <PasswordInput {...p} name="newPassword" autoComplete="new-password" required />}</Field>
          <Field label="Repeat new password" error={form.fields.confirm}>{(p) => <PasswordInput {...p} name="confirm" autoComplete="new-password" required />}</Field>
          <SubmitButton pending={form.pending} className="w-full">Change password</SubmitButton>
        </form>
      ) : <p className="text-muted-foreground">This link is incomplete. <Link href="/forgot-password" className="font-semibold text-primary hover:underline">Get a new link</Link></p>}
    </>
  );
}
