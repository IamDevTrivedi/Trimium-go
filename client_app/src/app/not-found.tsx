import { ArrowUpRightIcon, HomeIcon } from "lucide-react";
import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { config } from "@/config/env";

export const metadata: Metadata = {
  title: "Page not found",
  description:
    "This Trimium page may have moved or never existed, or the link you followed may have expired. Double-check the address or head back home.",
};

export default function NotFound() {
  return (
    <main className="relative flex flex-1 flex-col items-center justify-center overflow-hidden bg-background px-6 py-10 text-foreground">
      <div
        aria-hidden="true"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 left-1/2 h-64 w-md -translate-x-1/2 -translate-y-1/2 rounded-full bg-foreground/5 blur-3xl"
      />

      <div className="relative flex w-full max-w-lg flex-col items-center gap-6 text-center">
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

        <div className="flex flex-col items-center gap-4">
          <p
            aria-hidden="true"
            className="bg-linear-to-b from-foreground via-foreground/85 to-foreground/20 bg-clip-text font-mono text-[clamp(4.75rem,16vw,8.5rem)] leading-none font-semibold tracking-[-0.07em] text-transparent tabular-nums select-none"
          >
            404
          </p>

          <div className="flex flex-col items-center gap-2 text-balance">
            <h1 className="font-heading text-2xl font-semibold tracking-tight sm:text-3xl">
              Page not found
            </h1>
            <p className="max-w-md text-sm/relaxed text-muted-foreground sm:text-base/relaxed">
              This page may have moved or never existed, or the link you
              followed may have expired. Double-check the address or head back
              home.
            </p>
          </div>
        </div>

        <div className="flex w-full flex-col items-center justify-center gap-3 sm:w-auto sm:flex-row">
          <Button
            size="lg"
            nativeButton={false}
            className="w-full sm:w-auto"
            render={<Link href="/" />}
          >
            <HomeIcon data-icon="inline-start" />
            Back to home
          </Button>
          <Button
            variant="outline"
            size="lg"
            nativeButton={false}
            className="w-full sm:w-auto"
            render={<Link href={config.frontendLanderUrl} />}
          >
            Visit Trimium
            <ArrowUpRightIcon data-icon="inline-end" />
          </Button>
        </div>

        <div className="flex w-full max-w-xs flex-col items-center gap-3">
          <Separator />
          <p className="font-mono text-xs text-muted-foreground">
            Trimium
          </p>
        </div>
      </div>
    </main>
  );
}
