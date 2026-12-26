"use client";

import { ThemeProvider } from "next-themes";
import { type ReactNode, useEffect, useState } from "react";
import { Provider } from "react-redux";
import { Toaster } from "@/components/ui/toast";
import { restoreSession } from "@/features/auth/restore-session";
import { sessionExpired, tokenIssued } from "@/features/auth/session-slice";
import { setAuthBridge } from "@/lib/api/auth-bridge";
import { useAppDispatch, useAppSelector } from "@/lib/store/hooks";
import { makeStore } from "@/lib/store/store";

export function AppProviders({ children }: { children: ReactNode }) {
  const [store] = useState(makeStore);
  const [serverState] = useState(() => store.getState());

  useEffect(() => {
    setAuthBridge({
      getAccessToken: () => store.getState().session.accessToken,
      tokenIssued: (accessToken) => store.dispatch(tokenIssued(accessToken)),
      sessionExpired: () => {
        if (store.getState().session.status === "authenticated") {
          store.dispatch(sessionExpired());
        }
      },
    });
  }, [store]);

  return (
    <ThemeProvider
      attribute="class"
      defaultTheme="system"
      enableSystem
      disableTransitionOnChange
    >
      <Provider store={store} serverState={serverState}>
        <Toaster>
          <SessionRestorer />
          {children}
        </Toaster>
      </Provider>
    </ThemeProvider>
  );
}

function SessionRestorer() {
  const dispatch = useAppDispatch();
  const sessionStatus = useAppSelector((state) => state.session.status);

  useEffect(() => {
    if (sessionStatus === "unknown") void dispatch(restoreSession());
  }, [dispatch, sessionStatus]);

  return null;
}
