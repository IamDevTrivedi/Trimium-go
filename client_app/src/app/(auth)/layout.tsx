import Image from "next/image";
import Link from "next/link";
import { type ReactNode, Suspense } from "react";
import { AuthCardSkeleton } from "@/components/auth-card";

export default function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <main className="relative flex flex-1 flex-col items-center justify-center overflow-hidden bg-background px-6 py-10 text-foreground">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 left-1/2 h-64 w-md -translate-x-1/2 -translate-y-1/2 rounded-full bg-foreground/5 blur-3xl"
      />
      <div className="relative flex w-full flex-col items-center gap-8">
        <Link
          href="/"
          aria-label="Trimium home"
          className="flex size-12 items-center justify-center rounded-2xl border border-border bg-card shadow-xs transition-transform duration-200 hover:scale-105 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
        >
          <Image
            src="/brand/brand-logo.svg"
            alt="Trimium"
            width={24}
            height={24}
            preload
          />
        </Link>
        <Suspense fallback={<AuthCardSkeleton />}>{children}</Suspense>
      </div>
    </main>
  );
}
