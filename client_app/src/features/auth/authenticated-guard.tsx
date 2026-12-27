"use client";

import { useRouter } from "next/navigation";
import { type ReactNode, useEffect } from "react";
import { sessionSlice } from "@/features/auth/session-slice";
import { SIGN_IN_COMMON_ROUTE } from "@/features/auth/sign-in/routes";
import { isSafeNextPath } from "@/features/navigation/navigation";
import { useAppSelector } from "@/lib/store/hooks";

export function AuthenticatedGuard({
  fallback,
  children,
}: {
  fallback: ReactNode;
  children: ReactNode;
}): ReactNode {
  const router = useRouter();
  const status = useAppSelector(sessionSlice.selectors.selectSessionStatus);

  useEffect(() => {
    if (status === "anonymous" || status === "unavailable") {
      const current = `${window.location.pathname}${window.location.search}`;
      const target = isSafeNextPath(current)
        ? `${SIGN_IN_COMMON_ROUTE}?next=${encodeURIComponent(current)}`
        : SIGN_IN_COMMON_ROUTE;
      router.replace(target);
    }
  }, [router, status]);

  if (status === "unknown") {
    return fallback;
  }

  if (status === "authenticated") {
    return children;
  }

  return null;
}
