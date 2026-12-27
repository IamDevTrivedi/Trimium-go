import Link from "next/link";
import { config } from "@/config/env";
import { BrandTile } from "./brand-mark";

export function AuthHeader() {
  return (
    <header className="w-full px-6 pt-6">
      <div className="mx-auto flex w-full max-w-6xl items-center">
        <Link
          href={config.frontendLanderUrl}
          aria-label="Trimium — Website"
          className="flex min-w-0 items-center gap-2.5 rounded-xl transition-opacity hover:opacity-80 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
        >
          <BrandTile size="sm" />
          <span className="truncate text-sm font-medium text-foreground">
            Trimium
          </span>
        </Link>
      </div>
    </header>
  );
}
