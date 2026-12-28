"use client";

import { useQueryClient } from "@tanstack/react-query";
import { BarChart3, Bell, ClipboardCheck, LayoutDashboard, List, LogOut, Map as MapIcon, Megaphone, Monitor, Moon, Plus, Settings, Sun, Users } from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useTheme } from "next-themes";
import { useEffect } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { api, ApiError, isAdmin, type User } from "@/lib/api";
import { initials } from "@/lib/labels";
import { useAction, useLiveUpdates, useMe, useNotices } from "@/lib/queries";
import { cn } from "@/lib/utils";
import { Logo, QueryState } from "./common";

const NAV = [
  { href: "/dashboard", label: "Overview", icon: LayoutDashboard },
  { href: "/map", label: "Map", icon: MapIcon },
  { href: "/threat", label: "Incidents", icon: List },
  { href: "/alerts", label: "Official alerts", icon: Megaphone },
  { href: "/community", label: "Community", icon: Users },
  { href: "/analytics", label: "Trends", icon: BarChart3 },
];

function useSignOut() {
  const client = useQueryClient();
  const router = useRouter();
  return async () => {
    try {
      await api("/auth/logout", { method: "POST" });
    } catch {
      toast.error("Couldn't sign you out. Check your connection and try again.");
      return;
    }
    router.push("/login");
    client.clear();
  };
}

function AccountMenu({ user }: { user: User }) {
  const { setTheme } = useTheme();
  const signOut = useSignOut();
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <button aria-label={`${initials(user.name)}, account menu`} className="press grid size-10 place-items-center rounded-full bg-secondary text-sm font-bold">{initials(user.name)}</button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-60 rounded-xl">
        <DropdownMenuLabel><span className="block truncate">{user.name}</span><span className="block font-normal text-muted-foreground">{user.role === "admin" ? "Admin" : user.organization}</span></DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem asChild><Link href="/alerts"><Megaphone />Official alerts</Link></DropdownMenuItem>
        <DropdownMenuItem asChild><Link href="/community"><Users />Community</Link></DropdownMenuItem>
        <DropdownMenuItem asChild><Link href="/analytics"><BarChart3 />Trends</Link></DropdownMenuItem>
        <DropdownMenuItem asChild><Link href="/settings"><Settings />Settings</Link></DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={() => setTheme("light")}><Sun />Light</DropdownMenuItem>
        <DropdownMenuItem onClick={() => setTheme("dark")}><Moon />Dark</DropdownMenuItem>
        <DropdownMenuItem onClick={() => setTheme("system")}><Monitor />Match device</DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={signOut}><LogOut />Sign out</DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

export function AppShell({ children }: { children: React.ReactNode }) {
  const me = useMe();
  const path = usePathname();
  const router = useRouter();
  const signedOut = me.error instanceof ApiError && me.error.status === 401;
  useEffect(() => { if (signedOut) router.replace(`/login?next=${encodeURIComponent(path)}`); }, [signedOut, path, router]);
  if (!me.data || signedOut) return <div className="mx-auto max-w-3xl p-6 pt-24">{!signedOut && <QueryState query={me} />}</div>;
  return <Shell user={me.data} path={path}>{children}</Shell>;
}

function Shell({ user, path, children }: { user: User; path: string; children: React.ReactNode }) {
  useLiveUpdates();
  const unread = useNotices().data?.unread ?? 0;
  const resend = useAction(() => api("/me/verification", { method: "POST" }), [], "Verification email sent");
  const admin = isAdmin(user);
  const items = admin ? [...NAV, { href: "/admin", label: "Review", icon: ClipboardCheck }] : NAV;
  const active = (href: string) => (href === "/threat" ? path.startsWith("/threat") && path !== "/threat/report" : path === href);
  const tabs = [NAV[0], NAV[1], null, NAV[2], admin ? items[6] : NAV[4]];
  return (
    <div className="min-h-dvh md:pl-60">
      <a href="#main" className="sr-only z-50 rounded-lg bg-primary px-4 py-2 text-primary-foreground focus:not-sr-only focus:fixed focus:left-4 focus:top-4">Skip to content</a>
      <aside className="glass fixed inset-y-0 left-0 z-30 hidden w-60 flex-col border-r p-4 md:flex">
        <div className="px-2 py-2"><Logo href="/dashboard" /></div>
        <Button asChild className="my-4"><Link href="/threat/report"><Plus />Report incident</Link></Button>
        <nav aria-label="Main" className="space-y-1">
          {items.map((i) => (
            <Link key={i.href} href={i.href} aria-current={active(i.href) ? "page" : undefined} className={cn("press flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium", active(i.href) ? "bg-primary/10 font-semibold text-primary" : "hover:bg-muted")}>
              <i.icon className="size-4.5" aria-hidden />{i.label}
            </Link>
          ))}
        </nav>
      </aside>

      <header className="glass sticky top-0 z-20 flex h-16 items-center justify-between gap-2 px-4 md:justify-end md:px-8">
        <div className="md:hidden"><Logo href="/dashboard" /></div>
        <div className="flex items-center gap-1.5">
          <Button asChild variant="ghost" size="icon" className="relative rounded-full">
            <Link href="/notifications" aria-label={unread ? `Notifications, ${unread} unread` : "Notifications"}>
              <Bell className="size-5" />
              {unread > 0 && <span className="absolute -right-0.5 -top-0.5 grid h-5 min-w-5 place-items-center rounded-full bg-destructive px-1 text-xs font-bold text-white dark:text-background">{unread > 9 ? "9+" : unread}</span>}
            </Link>
          </Button>
          <AccountMenu user={user} />
        </div>
      </header>

      <main id="main" className="mx-auto max-w-6xl px-4 pb-32 pt-4 md:px-8 md:pb-16">
        {!user.emailVerified && (
          <div className="mb-6 flex flex-wrap items-center justify-between gap-3 rounded-xl bg-secondary px-4 py-3 text-sm">
            <p>Verify <strong className="break-all">{user.email}</strong> to report, confirm and comment.</p>
            <Button size="sm" variant="outline" disabled={resend.isPending} onClick={() => resend.mutate(undefined)}>Send the link again</Button>
          </div>
        )}
        {user.adminPaused && (
          <div className="mb-6 flex flex-wrap items-center justify-between gap-3 rounded-xl bg-secondary px-4 py-3 text-sm">
            <p>Turn on two-step sign-in to use your admin tools.</p>
            <Button asChild size="sm" variant="outline"><Link href="/settings#two-step">Turn it on</Link></Button>
          </div>
        )}
        {children}
      </main>

      <nav aria-label="Main" className="glass fixed inset-x-0 bottom-0 z-30 grid grid-cols-5 items-center border-t px-2 pb-[env(safe-area-inset-bottom)] md:hidden">
        {tabs.map((i) => i ? (
          <Link key={i.href} href={i.href} aria-current={active(i.href) ? "page" : undefined} className={cn("press flex flex-col items-center gap-0.5 py-2.5 text-xs font-medium", active(i.href) ? "text-primary" : "text-muted-foreground")}>
            <i.icon className="size-5.5" aria-hidden />{i.label}
          </Link>
        ) : (
          <Link key="report" href="/threat/report" aria-label="Report incident" className="press mx-auto grid size-12 place-items-center rounded-full bg-primary text-primary-foreground"><Plus className="size-6" /></Link>
        ))}
      </nav>
    </div>
  );
}
