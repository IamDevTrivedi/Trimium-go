import { HttpResponse, delay, http as mswHttp } from "msw";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { sessionExpired, tokenIssued } from "@/features/auth/session-slice";
import { setAuthBridge } from "@/lib/api/auth-bridge";
import { http } from "@/lib/api/http";
import type { Envelope, ApiError } from "@/lib/api/response";
import { toast } from "@/lib/toast";
import { API_BASE_URL, envelope, errorEnvelope } from "@/test/msw-handlers";
import { createTestServer } from "@/test/setup-msw";

// The session-expired listener in store.ts shows a toast via toast.info.
// Unlike the unit project, vi.mock cannot replace @/lib/toast here: the
// integration project's setup file (setup-msw.ts) imports @/lib/store/store
// before this test file runs, so store.ts already captured the real toast
// binding by the time any hoisted vi.mock would apply. Spying on the live
// façade method intercepts the same object store.ts calls into.
const toastInfo = vi.spyOn(toast, "info").mockImplementation(() => "mocked");

// Module-scope call registers the MSW lifecycle hooks on this file's suite
// and hands back a per-test store (see setup-msw.ts for the contract).
const testServer = createTestServer();

const PROTECTED_URL = `${API_BASE_URL}/auth/sessions`;
const REFRESH_URL = `${API_BASE_URL}/auth/refresh`;

type SessionsMetadata = { ok: boolean };

// Wire the singleton axios instance's auth bridge to THIS test's fresh store,
// exactly like app/providers.tsx does for the real app.
function wireAuthBridge() {
  const store = testServer.store;
  setAuthBridge({
    getAccessToken: () => store.getState().session.accessToken,
    tokenIssued: (accessToken) => store.dispatch(tokenIssued(accessToken)),
    sessionExpired: () => {
      if (store.getState().session.status === "authenticated") {
        store.dispatch(sessionExpired());
      }
    },
  });
}

// setup-msw's beforeEach (fresh store) is registered before this one, so the
// bridge is always wired to the store of the test about to run.
beforeEach(() => {
  wireAuthBridge();
  toastInfo.mockClear();
});

function protectedHandler(captured: string[], freshToken: string) {
  return mswHttp.get(PROTECTED_URL, ({ request }) => {
    const authorization = request.headers.get("Authorization") ?? "";
    captured.push(authorization);
    if (authorization === `Bearer ${freshToken}`) {
      return HttpResponse.json(envelope({ ok: true }));
    }
    return HttpResponse.json(errorEnvelope("token expired"), { status: 401 });
  });
}

describe("http axios instance auth lifecycle", () => {
  it("attaches the stored access token as a Bearer Authorization header", async () => {
    testServer.store.dispatch(tokenIssued("integration-bearer-token"));
    const captured: string[] = [];
    testServer.server.use(
      mswHttp.get(PROTECTED_URL, ({ request }) => {
        captured.push(request.headers.get("Authorization") ?? "<missing>");
        return HttpResponse.json(envelope({ ok: true }));
      }),
    );

    const { data } = await http.get<Envelope<SessionsMetadata>>(PROTECTED_URL);

    expect(captured).toEqual(["Bearer integration-bearer-token"]);
    expect(data.metadata).toEqual({ ok: true });
  });

  it("refreshes an expired token once, replays the request, and stores the new token", async () => {
    const store = testServer.store;
    store.dispatch(tokenIssued("stale-token"));
    const captured: string[] = [];
    testServer.server.use(
      protectedHandler(captured, "fresh-token"),
      mswHttp.post(REFRESH_URL, () =>
        HttpResponse.json(envelope({ access_token: "fresh-token" })),
      ),
    );

    const { data } = await http.get<Envelope<SessionsMetadata>>(PROTECTED_URL);

    expect(captured).toEqual(["Bearer stale-token", "Bearer fresh-token"]);
    expect(data.metadata).toEqual({ ok: true });
    expect(store.getState().session.accessToken).toBe("fresh-token");
    expect(store.getState().session.status).toBe("authenticated");
  });

  it("ends the session when the refresh request itself is rejected", async () => {
    const store = testServer.store;
    store.dispatch(tokenIssued("expired-token"));
    testServer.server.use(
      mswHttp.get(PROTECTED_URL, () =>
        HttpResponse.json(errorEnvelope("token expired"), { status: 401 }),
      ),
      mswHttp.post(REFRESH_URL, () =>
        HttpResponse.json(errorEnvelope("refresh rejected"), { status: 401 }),
      ),
    );

    // The original request still rejects with its own 401 ApiError.
    await expect(http.get(PROTECTED_URL)).rejects.toMatchObject({
      name: "ApiError",
      kind: "http",
      status: 401,
      message: "token expired",
    } satisfies Partial<ApiError>);

    expect(store.getState().session.status).toBe("anonymous");
    expect(store.getState().session.accessToken).toBeNull();
    // The sessionExpired listener shows the signed-out toast; listener
    // effects run after the dispatch resolves, so poll for the call.
    await vi.waitFor(() => {
      expect(toastInfo).toHaveBeenCalledWith({
        title: "Signed out",
        description: "Your session has ended. Sign in again.",
      });
    });
  });

  it("refreshes only once when two protected requests expire concurrently", async () => {
    const store = testServer.store;
    store.dispatch(tokenIssued("stale-token"));
    let refreshHits = 0;
    const captured: string[] = [];
    testServer.server.use(
      protectedHandler(captured, "shared-fresh-token"),
      mswHttp.post(REFRESH_URL, async () => {
        refreshHits += 1;
        // Hold the refresh response open so both 401 interceptors are
        // pending before either one can replay its request.
        await delay(20);
        return HttpResponse.json(
          envelope({ access_token: "shared-fresh-token" }),
        );
      }),
    );

    const [first, second] = await Promise.all([
      http.get<Envelope<SessionsMetadata>>(PROTECTED_URL),
      http.get<Envelope<SessionsMetadata>>(PROTECTED_URL),
    ]);

    // Single-flight: one refresh on the wire, but both requests replayed.
    expect(refreshHits).toBe(1);
    expect(captured).toEqual([
      "Bearer stale-token",
      "Bearer stale-token",
      "Bearer shared-fresh-token",
      "Bearer shared-fresh-token",
    ]);
    expect(first.data.metadata).toEqual({ ok: true });
    expect(second.data.metadata).toEqual({ ok: true });
    expect(store.getState().session.accessToken).toBe("shared-fresh-token");
  });

  it("rejects with a network ApiError when the connection fails", async () => {
    testServer.server.use(
      mswHttp.get(PROTECTED_URL, () => HttpResponse.error()),
    );

    await expect(http.get(PROTECTED_URL)).rejects.toMatchObject({
      name: "ApiError",
      kind: "network",
      message: "You appear to be offline. Check your connection and try again.",
    } satisfies Partial<ApiError>);
  });

  it("omits the Authorization header when skipAuth is set", async () => {
    testServer.store.dispatch(tokenIssued("should-not-appear"));
    const captured: Array<string | null> = [];
    testServer.server.use(
      mswHttp.get(PROTECTED_URL, ({ request }) => {
        captured.push(request.headers.get("Authorization"));
        return HttpResponse.json(envelope(null));
      }),
    );

    await http.get(PROTECTED_URL, { skipAuth: true });

    expect(captured).toEqual([null]);
  });
});
