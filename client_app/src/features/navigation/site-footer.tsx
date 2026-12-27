import { ArrowUpRightIcon } from "lucide-react";
import Link from "next/link";
import { Separator } from "@/components/ui/separator";
import { config } from "@/config/env";
import { ThemeSwitcher } from "./theme-switcher";

export function SiteFooter() {
  return (
    <footer className="mx-auto mt-auto flex w-full max-w-6xl flex-col gap-4 px-6 py-6">
      <Separator />
      <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 text-xs text-muted-foreground">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <span>© 2026 Trimium</span>
          <Separator orientation="vertical" className="h-3 self-center" />
          <Link
            href={config.frontendLanderUrl}
            className="inline-flex items-center gap-1 transition-colors hover:text-foreground"
          >
            Visit Trimium
            <ArrowUpRightIcon className="size-3.5" aria-hidden="true" />
          </Link>
        </div>
        <ThemeSwitcher />
      </div>
    </footer>
  );
}
