import { type ReactNode, Suspense } from "react";
import { AuthCardSkeleton } from "@/components/auth-card";
import { PendingSignInGuard } from "@/features/auth/sign-in/pending-sign-in-guard";
import { AuthHeader } from "@/features/navigation/auth-header";
import { SiteFooter } from "@/features/navigation/site-footer";

export default function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <>
      <AuthHeader />
      <main className="relative flex flex-1 flex-col items-center justify-center overflow-hidden bg-background px-6 py-10 text-foreground">
        <div
          aria-hidden="true"
          className="pointer-events-none absolute top-1/2 left-1/2 h-64 w-md -translate-x-1/2 -translate-y-1/2 rounded-full bg-foreground/5 blur-3xl"
        />
        <div className="relative flex w-full flex-col items-center">
          <PendingSignInGuard />
          <Suspense fallback={<AuthCardSkeleton />}>{children}</Suspense>
        </div>
      </main>
      <SiteFooter />
    </>
  );
}
