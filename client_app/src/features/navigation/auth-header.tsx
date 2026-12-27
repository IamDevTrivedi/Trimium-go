import Link from "next/link";
import { SIGN_IN_COMMON_ROUTE } from "@/features/auth/sign-in/routes";
import { BrandTile } from "./brand-mark";

export function AuthHeader() {
  return (
    <header className="w-full px-6 pt-6">
      <div className="mx-auto flex w-full max-w-6xl items-center">
        <Link
          href={SIGN_IN_COMMON_ROUTE}
          aria-label="Trimium — Sign in"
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
