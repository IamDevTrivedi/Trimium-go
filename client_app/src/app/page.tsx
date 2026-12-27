"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { sessionSlice } from "@/features/auth/session-slice";
import {
  SIGN_IN_COMMON_ROUTE,
  WORKSPACES_ROUTE,
} from "@/features/auth/sign-in/routes";
import { useAppSelector } from "@/lib/store/hooks";

export default function Home() {
  const router = useRouter();
  const status = useAppSelector(sessionSlice.selectors.selectSessionStatus);

  useEffect(() => {
    if (status === "authenticated") {
      router.replace(WORKSPACES_ROUTE);
    } else if (status === "anonymous" || status === "unavailable") {
      router.replace(SIGN_IN_COMMON_ROUTE);
    }
  }, [router, status]);

  return null;
}
