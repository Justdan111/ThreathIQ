export type Severity = "low" | "medium" | "high" | "critical";
export type Status = "pending" | "verified" | "rejected" | "resolved";
export type Category = "accident" | "suspicious" | "assault" | "theft" | "hazard" | "closure" | "natural" | "other";
export type Role = "user" | "admin";
export type Vote = "confirm" | "flag" | "";

export type User = {
  id: string; name: string; email: string; organization: string; phone: string;
  role: Role; emailVerified: boolean; createdAt: string;
  twoStep: boolean;
  /** An admin whose admin tools are off until two-step sign-in is on. */
  adminPaused: boolean;
};
export const isAdmin = (u?: User) => u?.role === "admin" && !u.adminPaused;
export type Person = { id: string; name: string; role: Role };
export type Incident = {
  id: string; category: Category; title: string; description: string; location: string;
  lat: number | null; lng: number | null; approximate: boolean; detailsRemoved: boolean;
  severity: Severity; status: Status; verified: boolean;
  confidence: number; anonymous: boolean; reviewNote: string; reviewedAt: string | null;
  createdAt: string; updatedAt: string; confirmations: number; flags: number; comments: number;
  myVote: Vote | null; mine: boolean; reportedBy: Person | null;
  evidence?: { id: string; width: number; height: number }[];
};
export type IncidentPage = { incidents: Incident[]; pagination: { page: number; limit: number; total: number; totalPages: number } };
export type MapPoint = Pick<Incident, "id" | "title" | "location" | "category" | "severity" | "status" | "createdAt"> & { lat: number; lng: number };
export type Comment = { id: string; body: string; createdAt: string; mine: boolean; author: Person };
export type Metric = { value: number; change: number | null };
export type Stats = { activeIncidents: Metric; highRiskAreas: Metric; totalIncidents: Metric; communityReports: Metric; recentIncidents: Incident[] };
export type Notice = { id: string; kind: "area" | "review" | "moderation" | "comment" | "official"; title: string; body: string; incidentId: string | null; updateId: string | null; readAt: string | null; createdAt: string };
export type AlertArea = { id: string; label: string; lat: number; lng: number; radiusKm: number; minSeverity: Severity };
export type Analytics = {
  daily: ({ date: string } & Record<Severity, number>)[];
  categories: { key: Category; count: number }[];
  statuses: { key: Status; count: number }[];
  locations: { key: string; count: number }[];
  medianReviewHours: number | null;
};
export type Contributor = { id: string; name: string; role: Role; organization: string; verifiedReports: number; confirmations: number };

export type OfficialUpdate = {
  id: string; source: string; title: string; summary: string; instruction: string; area: string;
  severity: Severity; url: string; publishedAt: string; expiresAt: string | null;
};
export type Agency = { key: string; name: string; automatic: boolean; checkedAt: string | null };
export type AuditEntry = { id: number; actor: string; action: string; targetId: string; target: string; createdAt: string };

export class ApiError extends Error {
  constructor(message: string, public status: number, public code = "", public fields: Record<string, string> = {}) {
    super(message);
  }
}

export async function api<T = undefined>(path: string, options: { method?: string; body?: unknown; form?: FormData } = {}): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`/api/v1${path}`, {
      method: options.method ?? "GET",
      headers: options.body === undefined ? undefined : { "Content-Type": "application/json" },
      body: options.form ?? (options.body === undefined ? undefined : JSON.stringify(options.body)),
    });
  } catch {
    throw new ApiError("Can't reach ThreatIQ. Check your connection and try again.", 0, "OFFLINE");
  }
  const json = await res.json().catch(() => null);
  if (!json) throw new ApiError("ThreatIQ isn't responding. Try again in a moment.", res.status);
  if (!json.success) throw new ApiError(json.error, res.status, json.code, json.fields);
  return json.data as T;
}
