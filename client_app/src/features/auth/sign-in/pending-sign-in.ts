import { useSyncExternalStore } from "react";
import type { SignInRequest } from "@/features/auth/types";

export type PendingSignIn = SignInRequest & { deviceName: string };

let pendingSignIn: PendingSignIn | null = null;
const listeners = new Set<() => void>();

function emitChange(): void {
  for (const listener of listeners) {
    listener();
  }
}

function getPendingSignIn(): PendingSignIn | null {
  return pendingSignIn;
}

function getNoPendingSignIn(): null {
  return null;
}

function subscribeToPendingSignIn(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function rememberPendingSignIn(credentials: PendingSignIn): void {
  pendingSignIn = credentials;
  emitChange();
}

export function forgetPendingSignIn(): void {
  if (pendingSignIn === null) {
    return;
  }
  pendingSignIn = null;
  emitChange();
}

export function usePendingSignIn(): PendingSignIn | null {
  return useSyncExternalStore(
    subscribeToPendingSignIn,
    getPendingSignIn,
    getNoPendingSignIn,
  );
}
