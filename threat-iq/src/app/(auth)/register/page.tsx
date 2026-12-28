"use client";

import { useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Field, Notice, PasswordInput, SubmitButton } from "@/components/common";
import { Input } from "@/components/ui/input";
import { api } from "@/lib/api";
import { useForm } from "@/lib/use-form";

export default function RegisterPage() {
  const router = useRouter();
  const client = useQueryClient();
  const form = useForm(async (d) => {
    await api("/auth/register", { method: "POST", body: d });
    client.clear();
    router.push("/dashboard");
  });
  const f = form.fields;
  return (
    <>
      <h1 className="type-title mb-6">Create your account</h1>
      <form {...form.bind} noValidate className="space-y-5">
        {form.message && <Notice tone="error">{form.message}</Notice>}
        <Field label="Full name" error={f.name}>{(p) => <Input {...p} name="name" autoComplete="name" />}</Field>
        <Field label="Email" error={f.email}>{(p) => <Input {...p} name="email" type="email" autoComplete="email" />}</Field>
        <Field label="Community or organization (optional)" error={f.organization}>{(p) => <Input {...p} name="organization" autoComplete="organization" />}</Field>
        <Field label="Password" error={f.password} hint="At least 12 characters, with an uppercase letter, a number and a symbol.">{(p) => <PasswordInput {...p} name="password" autoComplete="new-password" />}</Field>
        <Field label="Repeat password" error={f.confirmPassword}>{(p) => <PasswordInput {...p} name="confirmPassword" autoComplete="new-password" />}</Field>
        <SubmitButton pending={form.pending} className="w-full">Create account</SubmitButton>
      </form>
      <p className="mt-6 text-center text-muted-foreground">Already have an account? <Link href="/login" className="font-semibold text-primary hover:underline">Sign in</Link></p>
    </>
  );
}
