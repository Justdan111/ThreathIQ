"use client";

import { useState } from "react";
import { ApiError } from "./api";

/** Runs a form's submit, holding its pending state, message and field errors. */
export function useForm(submit: (data: Record<string, string>) => Promise<void>) {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const onSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const form = e.currentTarget;
    setPending(true);
    setError(null);
    try {
      await submit(Object.fromEntries(new FormData(form)) as Record<string, string>);
    } catch (err) {
      const failure = err instanceof ApiError ? err : new ApiError("Something went wrong. Try again.", 0);
      setError(failure);
      const first = Object.keys(failure.fields)[0];
      if (first) form.querySelector<HTMLElement>(`[name="${first}"]`)?.focus();
    } finally {
      setPending(false);
    }
  };
  // Correcting a field clears its error straight away.
  const onInput = (e: React.FormEvent<HTMLFormElement>) => {
    const { name } = e.target as HTMLInputElement;
    if (!error?.fields[name]) return;
    const rest = Object.fromEntries(Object.entries(error.fields).filter(([k]) => k !== name));
    setError(Object.keys(rest).length ? new ApiError(error.message, error.status, error.code, rest) : null);
  };
  const fields = error?.fields ?? {};
  // A field error already shows beside its input.
  // "post" keeps passwords out of the URL if someone submits before the page is ready.
  return { bind: { method: "post", onSubmit, onInput }, pending, fields, message: error && Object.keys(fields).length === 0 ? error.message : null };
}
