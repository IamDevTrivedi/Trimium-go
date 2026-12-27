"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { config } from "@/config/env";
import { sessionSlice } from "@/features/auth/session-slice";
import { WORKSPACES_ROUTE } from "@/features/auth/sign-in/routes";
import { useAppSelector } from "@/lib/store/hooks";

export default function Home() {
  const router = useRouter();
  const status = useAppSelector(sessionSlice.selectors.selectSessionStatus);

  useEffect(() => {
    if (status === "authenticated") {
      router.replace(WORKSPACES_ROUTE);
    } else if (status === "anonymous" || status === "unavailable") {
      window.location.replace(config.frontendLanderUrl);
    }
  }, [router, status]);

  return null;
}
