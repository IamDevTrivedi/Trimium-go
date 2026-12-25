"use client";

import { type FormEvent, useState } from "react";
import {
  useSignInMutation,
  useSignInWithMfaMutation,
  useSignOutMutation,
} from "@/features/auth/api";
import { restoreSession } from "@/features/auth/restore-session";
import {
  sessionExpired,
  sessionSlice,
  tokenIssued,
} from "@/features/auth/session-slice";
import { useUpdateProfileMutation } from "@/features/user/api";
import { useProfile } from "@/features/user/use-profile";
import { http, refreshAccessToken } from "@/lib/api/http";
import { type ApiError, toApiError } from "@/lib/api/response";
import { api } from "@/lib/api/rtk-query";
import { useAppDispatch, useAppSelector } from "@/lib/store/hooks";
import { toast, toastApiError } from "@/lib/toast";

type LogEntry = {
  id: number;
  time: string;
  label: string;
  detail: string;
};

function formatError(error: ApiError): string {
  const parts = [`kind=${error.kind}`];
  if (error.status !== null) parts.push(`status=${error.status}`);
  if (error.retryAfterSeconds !== null) {
    parts.push(`retryAfter=${error.retryAfterSeconds}s`);
  }
  parts.push(`msg=${error.message}`);
  return parts.join(" ");
}

function maskToken(token: string | null): string {
  if (!token) return "none";
  if (token.length <= 16) return `${token} (${token.length} chars)`;
  return `${token.slice(0, 10)}...${token.slice(-6)} (${token.length} chars)`;
}

export default function DebugAuthPage() {
  const dispatch = useAppDispatch();
  const status = useAppSelector(sessionSlice.selectors.selectSessionStatus);
  const accessToken = useAppSelector((state) => state.session.accessToken);
  const queryCount = useAppSelector(
    (state) => Object.keys(state[api.reducerPath].queries).length,
  );
  const mutationCount = useAppSelector(
    (state) => Object.keys(state[api.reducerPath].mutations).length,
  );

  const profileQuery = useProfile();
  const [signIn, signInState] = useSignInMutation();
  const [signInWithMfa, signInWithMfaState] = useSignInWithMfaMutation();
  const [signOut, signOutState] = useSignOutMutation();
  const [updateProfile, updateProfileState] = useUpdateProfileMutation();

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [mfaCode, setMfaCode] = useState("");
  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");
  const [username, setUsername] = useState("");
  const [logs, setLogs] = useState<LogEntry[]>([]);

  function appendLog(label: string, detail: string) {
    setLogs((prev) => [
      {
        id: Date.now() + Math.random(),
        time: new Date().toLocaleTimeString(),
        label,
        detail,
      },
      ...prev.slice(0, 39),
    ]);
  }

  async function handleSignIn(event: FormEvent) {
    event.preventDefault();
    try {
      const result = await signIn({ email, password }).unwrap();
      appendLog(
        "signIn",
        `flow=${result.flow} hasToken=${Boolean(result.access_token)}`,
      );
      if (result.flow === "ACCESS_GRANTED") {
        toast.success({ title: "Signed in" });
      } else {
        toast.info({ title: "MFA required", description: "Enter your code." });
      }
    } catch (error) {
      const apiErr = toApiError(error);
      appendLog("signIn error", formatError(apiErr));
      toastApiError(apiErr, "Sign in failed");
    }
  }

  async function handleSignInWithMfa() {
    try {
      const result = await signInWithMfa({
        email,
        password,
        code: mfaCode,
      }).unwrap();
      appendLog(
        "signInWithMfa",
        `flow=${result.flow} hasToken=${Boolean(result.access_token)}`,
      );
      toast.success({ title: "Signed in with MFA" });
    } catch (error) {
      const apiErr = toApiError(error);
      appendLog("signInWithMfa error", formatError(apiErr));
      toastApiError(apiErr, "MFA sign in failed");
    }
  }

  async function handleSignOut() {
    try {
      await signOut().unwrap();
      appendLog("signOut", "ok");
      toast.success({ title: "Signed out" });
    } catch (error) {
      const apiErr = toApiError(error);
      appendLog("signOut error", formatError(apiErr));
      toastApiError(apiErr, "Sign out failed");
    }
  }

  async function handleUpdateProfile(event: FormEvent) {
    event.preventDefault();
    try {
      const result = await updateProfile({
        first_name: firstName,
        last_name: lastName,
        username,
      }).unwrap();
      appendLog(
        "updateProfile",
        `${result.first_name} ${result.last_name} (@${result.username})`,
      );
      toast.success({ title: "Profile saved" });
    } catch (error) {
      const apiErr = toApiError(error);
      appendLog("updateProfile error", formatError(apiErr));
      toastApiError(apiErr, "Couldn't save your profile");
    }
  }

  async function handleRestoreSession() {
    const action = await dispatch(restoreSession());
    appendLog("restoreSession", JSON.stringify(action.payload ?? action.type));
  }

  async function handleManualRefresh() {
    const outcome = await refreshAccessToken();
    appendLog("refreshAccessToken", outcome.outcome);
  }

  async function handleSingleGetMe() {
    try {
      const { data } = await http.get("/user/me");
      appendLog("http.get /user/me", `ok success=${data?.success}`);
    } catch (error) {
      const apiErr = toApiError(error);
      appendLog("http.get /user/me error", formatError(apiErr));
    }
  }

  async function handleParallelGetMe() {
    const results = await Promise.allSettled([
      http.get("/user/me"),
      http.get("/user/me"),
    ]);
    const summary = results.map((result, index) =>
      result.status === "fulfilled"
        ? `#${index + 1}=ok`
        : `#${index + 1}=${formatError(toApiError(result.reason))}`,
    );
    appendLog("parallel 2x /user/me", summary.join(" | "));
  }

  async function handleCorruptAndParallel() {
    dispatch(tokenIssued("invalid.expired.token"));
    appendLog("corruptToken", "set accessToken=invalid.expired.token");
    await handleParallelGetMe();
  }

  async function handleCorruptAndPatch() {
    dispatch(tokenIssued("invalid.expired.token"));
    appendLog(
      "corruptAndPatch",
      "set accessToken=invalid.expired.token, calling updateProfile",
    );
    try {
      const result = await updateProfile({
        first_name: firstName,
        last_name: lastName,
        username,
      }).unwrap();
      appendLog(
        "corruptAndPatch ok",
        `${result.first_name} ${result.last_name} (@${result.username})`,
      );
      toast.success({ title: "Replay preserved body" });
    } catch (error) {
      const apiErr = toApiError(error);
      appendLog("corruptAndPatch error", formatError(apiErr));
      toastApiError(apiErr, "Corrupt & PATCH failed");
    }
  }

  function fillFromProfile() {
    if (!profileQuery.data) return;
    setFirstName(profileQuery.data.first_name);
    setLastName(profileQuery.data.last_name);
    setUsername(profileQuery.data.username);
  }

  const buttonClass =
    "rounded-md border border-border bg-secondary px-3 py-1.5 text-sm font-medium text-secondary-foreground transition-colors hover:bg-accent disabled:opacity-50";
  const primaryButtonClass =
    "rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-primary-foreground transition-opacity hover:opacity-90 disabled:opacity-50";
  const inputClass =
    "w-full rounded-md border border-border bg-background px-3 py-1.5 text-sm text-foreground outline-none focus:ring-2 focus:ring-ring";
  const cardClass = "rounded-lg border border-border bg-card p-4 space-y-3";

  return (
    <main className="mx-auto flex w-full max-w-4xl flex-col gap-4 p-6">
      <header className="flex flex-wrap items-center justify-between gap-2 border-b border-border pb-3">
        <div>
          <h1 className="text-xl font-semibold">Temporary Auth Debug Page</h1>
          <p className="text-sm text-muted-foreground">
            Delete <code>src/app/debug-auth/</code> after verifying section 6.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            className={buttonClass}
            onClick={() =>
              toast.info({
                title: "Info toast",
                description: "Toast rendering check.",
              })
            }
          >
            Info toast
          </button>
          <button
            type="button"
            className={buttonClass}
            onClick={() =>
              toastApiError(new Error("Sample error"), "Sample toastApiError")
            }
          >
            Error toast
          </button>
        </div>
      </header>

      <section className={cardClass}>
        <h2 className="text-sm font-semibold uppercase tracking-wide text-muted-foreground">
          Session & Cache State
        </h2>
        <div className="grid grid-cols-2 gap-2 text-sm sm:grid-cols-4">
          <div className="rounded-md border border-border p-2">
            <div className="text-xs text-muted-foreground">session.status</div>
            <div
              className="font-mono font-semibold"
              data-testid="session-status"
            >
              {status}
            </div>
          </div>
          <div className="rounded-md border border-border p-2">
            <div className="text-xs text-muted-foreground">accessToken</div>
            <div
              className="truncate font-mono text-xs"
              data-testid="access-token"
            >
              {maskToken(accessToken)}
            </div>
          </div>
          <div className="rounded-md border border-border p-2">
            <div className="text-xs text-muted-foreground">RTK queries</div>
            <div className="font-mono font-semibold" data-testid="query-count">
              {queryCount}
            </div>
          </div>
          <div className="rounded-md border border-border p-2">
            <div className="text-xs text-muted-foreground">RTK mutations</div>
            <div
              className="font-mono font-semibold"
              data-testid="mutation-count"
            >
              {mutationCount}
            </div>
          </div>
        </div>
        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            className={buttonClass}
            onClick={handleRestoreSession}
          >
            Dispatch restoreSession
          </button>
          <button
            type="button"
            className={buttonClass}
            onClick={handleManualRefresh}
          >
            Call refreshAccessToken()
          </button>
          <button
            type="button"
            className={buttonClass}
            onClick={() => {
              dispatch(tokenIssued("invalid.expired.token"));
              appendLog(
                "corruptToken",
                "set accessToken=invalid.expired.token",
              );
            }}
          >
            Corrupt access token
          </button>
          <button
            type="button"
            className={buttonClass}
            onClick={() => {
              dispatch(sessionExpired());
              appendLog("sessionExpired", "dispatched manually");
            }}
          >
            Dispatch sessionExpired
          </button>
          <button
            type="button"
            className={buttonClass}
            onClick={handleSingleGetMe}
          >
            1x http.get /user/me
          </button>
          <button
            type="button"
            className={buttonClass}
            onClick={handleParallelGetMe}
          >
            2x parallel /user/me
          </button>
          <button
            type="button"
            className={buttonClass}
            onClick={handleCorruptAndParallel}
          >
            Corrupt + 2x parallel /user/me
          </button>
        </div>
      </section>

      <div className="grid gap-4 md:grid-cols-2">
        <section className={cardClass}>
          <h2 className="text-sm font-semibold uppercase tracking-wide text-muted-foreground">
            Auth Actions
          </h2>
          <form className="space-y-2.5" onSubmit={handleSignIn}>
            <input
              type="email"
              className={inputClass}
              placeholder="Email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              required
            />
            <input
              type="password"
              className={inputClass}
              placeholder="Password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              required
            />
            <input
              type="text"
              className={inputClass}
              placeholder="MFA code (if required)"
              value={mfaCode}
              onChange={(event) => setMfaCode(event.target.value)}
            />
            <div className="flex flex-wrap gap-2">
              <button
                type="submit"
                className={primaryButtonClass}
                disabled={signInState.isLoading}
              >
                {signInState.isLoading ? "Signing in..." : "Sign in"}
              </button>
              <button
                type="button"
                className={buttonClass}
                onClick={handleSignInWithMfa}
                disabled={signInWithMfaState.isLoading}
              >
                Sign in with MFA
              </button>
              <button
                type="button"
                className={buttonClass}
                onClick={handleSignOut}
                disabled={signOutState.isLoading}
              >
                Sign out
              </button>
            </div>
          </form>
        </section>

        <section className={cardClass}>
          <div className="flex items-center justify-between gap-2">
            <h2 className="text-sm font-semibold uppercase tracking-wide text-muted-foreground">
              Profile (useProfile)
            </h2>
            <div className="flex gap-2">
              <button
                type="button"
                className={buttonClass}
                onClick={fillFromProfile}
              >
                Fill form
              </button>
              <button
                type="button"
                className={buttonClass}
                onClick={() => profileQuery.refetch()}
                disabled={status !== "authenticated"}
              >
                Refetch
              </button>
            </div>
          </div>
          <pre className="max-h-36 overflow-auto rounded-md border border-border bg-muted p-2 text-xs">
            {JSON.stringify(
              {
                isLoading: profileQuery.isLoading,
                isFetching: profileQuery.isFetching,
                isError: profileQuery.isError,
                error: profileQuery.error ?? null,
                data: profileQuery.data ?? null,
              },
              null,
              2,
            )}
          </pre>
          <form className="space-y-2" onSubmit={handleUpdateProfile}>
            <div className="grid grid-cols-2 gap-2">
              <input
                type="text"
                className={inputClass}
                placeholder="first_name"
                value={firstName}
                onChange={(event) => setFirstName(event.target.value)}
              />
              <input
                type="text"
                className={inputClass}
                placeholder="last_name"
                value={lastName}
                onChange={(event) => setLastName(event.target.value)}
              />
            </div>
            <input
              type="text"
              className={inputClass}
              placeholder="username"
              value={username}
              onChange={(event) => setUsername(event.target.value)}
            />
            <div className="flex flex-wrap gap-2">
              <button
                type="submit"
                className={primaryButtonClass}
                disabled={updateProfileState.isLoading}
              >
                {updateProfileState.isLoading ? "Saving..." : "Update profile"}
              </button>
              <button
                type="button"
                className={buttonClass}
                onClick={handleCorruptAndPatch}
                disabled={updateProfileState.isLoading}
              >
                Corrupt + PATCH profile
              </button>
            </div>
          </form>
        </section>
      </div>

      <section className={cardClass}>
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold uppercase tracking-wide text-muted-foreground">
            Event Log
          </h2>
          <button
            type="button"
            className={buttonClass}
            onClick={() => setLogs([])}
          >
            Clear
          </button>
        </div>
        <div className="max-h-56 overflow-auto rounded-md border border-border bg-muted p-2 font-mono text-xs">
          {logs.length === 0 ? (
            <div className="text-muted-foreground">No events yet.</div>
          ) : (
            logs.map((entry) => (
              <div
                key={entry.id}
                className="border-b border-border/50 py-1 last:border-0"
              >
                <span className="text-muted-foreground">[{entry.time}]</span>{" "}
                <span className="font-semibold">{entry.label}:</span>{" "}
                {entry.detail}
              </div>
            ))
          )}
        </div>
      </section>
    </main>
  );
}
