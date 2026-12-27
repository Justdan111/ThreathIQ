import type { Category, Severity, Status } from "./api";

/** How long the API keeps sensitive details: Days in backend/internal/retention. */
export const RETENTION_DAYS = 90;

export const SEVERITIES: Severity[] = ["critical", "high", "medium", "low"];

export const severityLabel: Record<Severity, string> = { critical: "Critical", high: "High", medium: "Medium", low: "Low" };
export const severityHint: Record<Severity, string> = {
  critical: "Lives are at risk now",
  high: "Someone could be hurt",
  medium: "Disruption, take care",
  low: "Good to know",
};
export const statusLabel: Record<Status, string> = { pending: "Unverified", verified: "Verified", rejected: "Rejected", resolved: "Resolved" };
export const categoryLabel: Record<Category, string> = {
  accident: "Traffic accident", suspicious: "Suspicious activity", assault: "Assault or violence", theft: "Theft or robbery",
  hazard: "Hazard", closure: "Road or area closure", natural: "Natural disaster", other: "Something else",
};
export const CATEGORIES = Object.keys(categoryLabel) as Category[];

const relative = new Intl.RelativeTimeFormat("en", { numeric: "auto", style: "short" });
export function timeAgo(iso: string, now = Date.now()) {
  const s = Math.round((new Date(iso).getTime() - now) / 1000);
  if (s > -60) return "just now";
  for (const [unit, size] of [["day", 86400], ["hour", 3600], ["minute", 60]] as const) {
    if (-s >= size) return relative.format(Math.trunc(s / size), unit);
  }
  return "just now";
}
export const fullDate = (iso: string) => new Date(iso).toLocaleString("en-NG", { dateStyle: "medium", timeStyle: "short" });
export const initials = (name: string) => name.trim().split(/\s+/).slice(0, 2).map((w) => w[0]).join("").toUpperCase();
export const plural = (n: number, one: string, many = one + "s") => `${n.toLocaleString()} ${n === 1 ? one : many}`;

// Only same-site paths, so a crafted sign-in link can't send someone elsewhere.
// Judged after parsing, because browsers drop tabs and resolve dots:
// "/<tab>/evil.com" and "/.//evil.com" both turn into "//evil.com".
export function safePath(p: unknown) {
  const base = "http://internal.invalid";
  if (typeof p !== "string" || !p.startsWith("/") || !URL.canParse(p, base)) return "/dashboard";
  const u = new URL(p, base);
  return u.origin === base && !u.pathname.startsWith("//") ? u.pathname + u.search + u.hash : "/dashboard";
}
