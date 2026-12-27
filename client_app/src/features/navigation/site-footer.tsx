import { ArrowUpRightIcon } from "lucide-react";
import Link from "next/link";
import { config } from "@/config/env";

export function SiteFooter() {
  return (
    <footer className="mx-auto mt-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-2 px-6 py-6 text-xs text-muted-foreground">
      <span>© 2026 Trimium</span>
      <Link
        href={config.frontendLanderUrl}
        className="inline-flex items-center gap-1 transition-colors hover:text-foreground"
      >
        Visit Trimium
        <ArrowUpRightIcon className="size-3.5" aria-hidden="true" />
      </Link>
    </footer>
  );
}
