import type { Metadata, Viewport } from "next";
import { headers } from "next/headers";
import { Providers } from "@/components/providers";
import "./globals.css";

export const metadata: Metadata = {
  title: { default: "ThreatIQ", template: "%s | ThreatIQ" },
  description: "Report what you see, check what others have seen, and get alerts for the places you care about.",
};

export const viewport: Viewport = {
  viewportFit: "cover",
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#f5f7f9" },
    { media: "(prefers-color-scheme: dark)", color: "#0e131a" },
  ],
};

export default async function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  const nonce = (await headers()).get("x-nonce") ?? undefined; // see proxy.ts
  return (
    <html lang="en" suppressHydrationWarning>
      <body><Providers nonce={nonce}>{children}</Providers></body>
    </html>
  );
}
