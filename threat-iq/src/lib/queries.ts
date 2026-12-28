"use client";

import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { toast } from "sonner";
import { api, type AlertArea, type Analytics, type AuditEntry, type Comment, type Contributor, type Incident, type IncidentPage, type MapPoint, type Agency, type Notice, type OfficialUpdate, type Stats, type User, type Vote } from "./api";

export const useMe = () => useQuery({ queryKey: ["me"], queryFn: () => api<User>("/me"), staleTime: 60_000 });
export const useStats = () => useQuery({ queryKey: ["incidents", "stats"], queryFn: () => api<Stats>("/dashboard/stats") });
export const useIncidents = (params: Record<string, string>) => {
  const query = new URLSearchParams(Object.entries(params).filter(([, v]) => v)).toString();
  return useQuery({ queryKey: ["incidents", "list", query], queryFn: () => api<IncidentPage>(`/incidents?${query}`), placeholderData: keepPreviousData });
};
export const useIncident = (id: string) => useQuery({ queryKey: ["incidents", "one", id], queryFn: () => api<Incident>(`/incidents/${id}`) });
export const useMapPoints = (days: string) => useQuery({ queryKey: ["incidents", "map", days], queryFn: () => api<MapPoint[]>(`/incidents/map?days=${days}`), placeholderData: keepPreviousData });
export const useAnalytics = (days: string) => useQuery({ queryKey: ["incidents", "analytics", days], queryFn: () => api<Analytics>(`/analytics?days=${days}`), placeholderData: keepPreviousData });
export const useContributors = () => useQuery({ queryKey: ["incidents", "contributors"], queryFn: () => api<Contributor[]>("/community/contributors") });
export const useComments = (id: string) => useQuery({ queryKey: ["comments", id], queryFn: () => api<Comment[]>(`/incidents/${id}/comments`) });
export const useNotices = () => useQuery({ queryKey: ["notices"], queryFn: () => api<{ notifications: Notice[]; unread: number }>("/notifications") });
export const useAreas = () => useQuery({ queryKey: ["areas"], queryFn: () => api<AlertArea[]>("/alert-areas") });

export const useOfficial = (toReview = false) => useQuery({ queryKey: ["official", toReview], queryFn: () => api<{ updates: OfficialUpdate[]; sources: Agency[] }>(toReview ? "/admin/updates" : "/updates"), refetchInterval: 5 * 60_000 });
export const useAudit = () => useQuery({ queryKey: ["audit"], queryFn: () => api<AuditEntry[]>("/admin/audit") });

/** A change to the server: refreshes the named queries and reports failures. */
export function useAction<V>(run: (v: V) => Promise<unknown>, refresh: string[], success?: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: run,
    onSuccess: () => {
      if (success) toast.success(success);
      return Promise.all(refresh.map((key) => client.invalidateQueries({ queryKey: [key] })));
    },
    onError: (e) => toast.error(e.message),
  });
}

export const useVote = (id: string) => useAction((vote: Vote) => api(`/incidents/${id}/vote`, { method: "PUT", body: { vote } }), ["incidents"]);
export const useReview = () =>
  useAction((v: { id: string; status: string; note?: string }) => api(`/incidents/${v.id}/review`, { method: "POST", body: { status: v.status, note: v.note ?? "" } }), ["incidents"]);

/** Refetches whatever the server says has changed. */
export function useLiveUpdates() {
  const client = useQueryClient();
  useEffect(() => {
    const source = new EventSource("/api/v1/events");
    let opened = false;
    source.onopen = () => {
      // Events sent while disconnected are gone, so catch up after a reconnect.
      if (opened) void client.invalidateQueries();
      opened = true;
    };
    source.onmessage = (m) => {
      const event = JSON.parse(m.data) as { kind: string; id?: string };
      if (event.kind === "incident" || event.kind === "comment") void client.invalidateQueries({ queryKey: ["incidents"] });
      if (event.kind === "comment") void client.invalidateQueries({ queryKey: ["comments", event.id] });
      if (event.kind === "official") void client.invalidateQueries({ queryKey: ["official"] });
      if (event.kind === "notification") {
        void client.invalidateQueries({ queryKey: ["notices"] });
        void client.invalidateQueries({ queryKey: ["me"] });
      }
    };
    return () => source.close();
  }, [client]);
}
