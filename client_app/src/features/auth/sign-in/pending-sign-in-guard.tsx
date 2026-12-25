"use client";

import { usePathname } from "next/navigation";
import { useEffect } from "react";
import { forgetPendingSignIn } from "@/features/auth/sign-in/pending-sign-in";
import { SIGN_IN_WITH_MFA_ROUTE } from "@/features/auth/sign-in/routes";

export function PendingSignInGuard() {
  const pathname = usePathname();

  useEffect(() => {
    if (pathname !== SIGN_IN_WITH_MFA_ROUTE) {
      forgetPendingSignIn();
    }
  }, [pathname]);

  useEffect(() => {
    return () => {
      forgetPendingSignIn();
    };
  }, []);

  return null;
}
