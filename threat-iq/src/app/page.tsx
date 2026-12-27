import Link from "next/link";
import { Logo } from "@/components/common";
import { SeverityMark } from "@/components/severity";
import { TrustDemo } from "@/components/trust-demo";
import { Button } from "@/components/ui/button";
import { SEVERITIES, severityHint, severityLabel } from "@/lib/labels";

const STEPS = [
  { title: "You report what you see", text: "Say what happened and where, and add photos if it's safe. Your name stays off the report unless you choose otherwise." },
  { title: "People nearby back it up", text: "Neighbours who saw it too can confirm it, or say it looks wrong. Every report shows how well supported it is." },
  { title: "An admin checks it", text: "Until then it's clearly marked as unverified. Reports that don't hold up are taken down." },
  { title: "The right people hear about it", text: "Once it's verified, anyone following that area gets an alert." },
];

export default function LandingPage() {
  return (
    <div>
      <header className="glass sticky top-0 z-20">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-5"><Logo />
          <div className="flex gap-1"><Button asChild variant="ghost"><Link href="/login">Sign in</Link></Button><Button asChild className="hidden sm:inline-flex"><Link href="/register">Create account</Link></Button></div>
        </div>
      </header>
      <main>
        <section className="mx-auto grid max-w-6xl items-center gap-12 px-5 pb-20 pt-10 md:pt-16 lg:grid-cols-[6fr_5fr]">
          <div>
            <h1 className="type-display">Know what&apos;s happening nearby, and how far to trust it.</h1>
            <p className="mt-5 max-w-[52ch] text-lg text-muted-foreground">Safety news usually arrives late, in a forwarded message no one can check. ThreatIQ gives your community one place to report it, confirm it and get alerts.</p>
            <div className="mt-8 flex flex-wrap gap-3"><Button asChild size="lg"><Link href="/register">Create account</Link></Button><Button asChild size="lg" variant="outline"><Link href="#how">See how it works</Link></Button></div>
          </div>
          <TrustDemo />
        </section>

        <section id="how" className="scroll-mt-16 border-y bg-card">
          <div className="mx-auto grid max-w-6xl gap-10 px-5 py-20 lg:grid-cols-[2fr_3fr]">
            <h2 className="type-title">From one sighting to an alert people can rely on</h2>
            <ol className="space-y-8">
              {STEPS.map((s, n) => (
                <li key={s.title} className="flex gap-5"><span aria-hidden className="w-7 shrink-0 text-3xl font-bold leading-none text-primary">{n + 1}</span>
                  <div><h3 className="type-heading">{s.title}</h3><p className="mt-1 max-w-[60ch] text-muted-foreground">{s.text}</p></div></li>
              ))}
            </ol>
          </div>
        </section>

        <section className="mx-auto max-w-6xl px-5 py-20">
          <h2 className="type-title max-w-xl">Signs you can read at a glance</h2>
          <p className="mt-2 max-w-[60ch] text-muted-foreground">Severity has a shape as well as a colour, on the map and in every list.</p>
          <ul className="mt-10 grid grid-cols-2 gap-x-6 gap-y-10 md:grid-cols-4">
            {SEVERITIES.map((s) => <li key={s}><SeverityMark severity={s} className="size-16 md:size-20" /><h3 className="type-heading mt-4">{severityLabel[s]}</h3><p className="text-muted-foreground">{severityHint[s]}</p></li>)}
          </ul>
        </section>

        <section className="border-t bg-card">
          <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-6 px-5 py-16"><h2 className="type-title max-w-lg">Your street already talks about this. Give it somewhere to check.</h2><Button asChild size="lg"><Link href="/register">Create account</Link></Button></div>
        </section>
      </main>
      <footer className="mx-auto max-w-6xl px-5 py-10 text-sm text-muted-foreground">ThreatIQ shares reports between people. It isn&apos;t an emergency service: if someone is in danger, call 112.</footer>
    </div>
  );
}
