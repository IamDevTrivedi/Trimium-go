import { renderHook, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import {
  forgetVerifiedId,
  rememberVerifiedId,
  useVerifiedId,
  VERIFIED_ID_KEYS,
} from "@/features/auth/verified-id";

// Mirrors the private VerifiedIdKey union in verified-id.ts.
type VerifiedIdKey = (typeof VERIFIED_ID_KEYS)[keyof typeof VERIFIED_ID_KEYS];

const KEY_CASES: ReadonlyArray<{ name: string; key: VerifiedIdKey }> = [
  { name: "signUpCreate", key: VERIFIED_ID_KEYS.signUpCreate },
  {
    name: "resetPasswordComplete",
    key: VERIFIED_ID_KEYS.resetPasswordComplete,
  },
];

describe.each(KEY_CASES)("useVerifiedId for the $name key", ({ key }) => {
  beforeEach(() => {
    window.sessionStorage.clear();
  });

  it("settles to false when nothing is remembered", async () => {
    const { result } = renderHook(() => useVerifiedId(key, "cid-123"));

    // The hook's pre-effect state is null, but renderHook wraps the mount
    // in act, which flushes the effect synchronously, so the first readable
    // value is already the settled boolean.
    await waitFor(() => {
      expect(result.current).toBe(false);
    });
  });

  it("settles to true when the remembered id matches", async () => {
    rememberVerifiedId(key, "cid-123");
    const { result } = renderHook(() => useVerifiedId(key, "cid-123"));

    await waitFor(() => {
      expect(result.current).toBe(true);
    });
  });

  it("settles to false when a different id is remembered", async () => {
    rememberVerifiedId(key, "someone-else");
    const { result } = renderHook(() => useVerifiedId(key, "cid-123"));

    await waitFor(() => {
      expect(result.current).toBe(false);
    });
  });

  it("settles back to false after forgetVerifiedId", async () => {
    rememberVerifiedId(key, "cid-123");
    const first = renderHook(() => useVerifiedId(key, "cid-123"));
    await waitFor(() => {
      expect(first.result.current).toBe(true);
    });

    forgetVerifiedId(key);

    // The hook does not subscribe to storage events, so the removal is
    // observed by a fresh instance.
    const second = renderHook(() => useVerifiedId(key, "cid-123"));
    await waitFor(() => {
      expect(second.result.current).toBe(false);
    });
  });
});
