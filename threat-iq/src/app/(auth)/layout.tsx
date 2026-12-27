import { Logo } from "@/components/common";

export default function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col px-5 py-8">
      <Logo />
      <div className="my-auto py-10">{children}</div>
    </main>
  );
}
