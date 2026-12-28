"use client";

import { useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { use, useState } from "react";
import { Notice, SubmitButton } from "@/components/common";
import { Button } from "@/components/ui/button";
import { api } from "@/lib/api";
import { useForm } from "@/lib/use-form";

// Verifies on a button press: mail scanners open links, which would use it up.
export default function VerifyEmailPage({ searchParams }: { searchParams: Promise<{ token?: string }> }) {
  const { token } = use(searchParams);
  const client = useQueryClient();
  const [done, setDone] = useState(false);
  const form = useForm(async () => {
    await api("/auth/verify-email", { method: "POST", body: { token } });
    await client.invalidateQueries({ queryKey: ["me"] });
    setDone(true);
  });
  if (done) return (
    <><h1 className="type-title mb-2">Your email is verified</h1><p className="mb-6 text-muted-foreground">You can now report, confirm and comment.</p>
      <Button asChild size="lg" className="w-full"><Link href="/dashboard">Open ThreatIQ</Link></Button></>
  );
  return (
    <form {...form.bind} className="space-y-5">
      <h1 className="type-title">Verify your email</h1>
      {form.message && <Notice tone="error">{form.message} Sign in to send another.</Notice>}
      {token ? <SubmitButton pending={form.pending} className="w-full">Verify my email</SubmitButton> : <p className="text-muted-foreground">Open the link in the email we sent you.</p>}
      <p><Link href="/login" className="font-semibold text-primary hover:underline">Go to sign in</Link></p>
    </form>
  );
}
