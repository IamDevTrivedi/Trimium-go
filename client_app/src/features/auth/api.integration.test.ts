import { HttpResponse, http } from "msw";
import { describe, expect, it, vi } from "vitest";
import type { AppStore, RootState } from "@/lib/store/store";
import {
  API_BASE_URL,
  envelope,
  errorEnvelope,
  sessionsMetadata,
  successfulSignIn,
} from "@/test/msw-handlers";
import { createTestServer } from "@/test/setup-msw";
import { authApi } from "./api";
import { sessionEnded, tokenIssued } from "./session-slice";

// Module-scope call registers the MSW lifecycle hooks on this file's suite
// and hands back a per-test store (see setup-msw.ts for the contract).
const testServer = createTestServer();

type ProvidedGraph = {
  // RTK Query 2.17 normalizes the provided-tags state:
  // tags inverts tag type/id -> query cache keys, keys maps cache key -> tags.
  tags: Record<string, Record<string, string[]>>;
  keys: Record<string, unknown[]>;
};

// The RTK Query reducer path is a dynamic key; read the provided-tags graph
// through a narrow structural cast of the api slice state.
function providedGraph(store: AppStore) {
  const state = store.getState() as RootState & {
    api: { provided: ProvidedGraph };
  };
  return state.api.provided;
}

describe("authApi against MSW-backed envelope handlers", () => {
  it("signIn posts the credentials and issues the returned access token", async () => {
    const captured: Array<Record<string, unknown>> = [];
    testServer.server.use(
      http.post(`${API_BASE_URL}/auth/signin/common`, async ({ request }) => {
        captured.push((await request.json()) as Record<string, unknown>);
        return HttpResponse.json(envelope(successfulSignIn));
      }),
    );

    await testServer.store
      .dispatch(
        authApi.endpoints.signIn.initiate({
          email: "user@example.com",
          password: "correct-horse-battery-staple",
        }),
      )
      .unwrap();

    const state = testServer.store.getState();
    // The store's signIn-fulfilled listener fires on the real dispatched
    // action, so the session slice picks up the token from the envelope.
    expect(state.session.status).toBe("authenticated");
    expect(state.session.accessToken).toBe("test-access-token");
    // The request the server actually received carried the form fields.
    expect(captured).toEqual([
      {
        email: "user@example.com",
        password: "correct-horse-battery-staple",
      },
    ]);
  });

  it("rejects with an http ApiError from the error envelope and keeps the session anonymous", async () => {
    const { store } = testServer;
    store.dispatch(sessionEnded());
    testServer.server.use(
      http.post(`${API_BASE_URL}/auth/signin/common`, () =>
        HttpResponse.json(errorEnvelope("Invalid email or password"), {
          status: 401,
        }),
      ),
    );

    const promise = store.dispatch(
      authApi.endpoints.signIn.initiate({
        email: "user@example.com",
        password: "definitely-wrong",
      }),
    );

    await expect(promise.unwrap()).rejects.toMatchObject({
      name: "ApiError",
      kind: "http",
      status: 401,
      message: "Invalid email or password",
    });

    const state = store.getState();
    expect(state.session.status).toBe("anonymous");
    expect(state.session.accessToken).toBeNull();
  });

  it("getSessions sends pagination params and returns the shaped payload", async () => {
    // The default handler echoes the request's page/limit into the response
    // pagination, so the echoed values prove the params crossed the wire.
    const sessions = await testServer.store
      .dispatch(authApi.endpoints.getSessions.initiate({ page: 2, limit: 5 }))
      .unwrap();

    expect(sessions.active_sessions).toHaveLength(1);
    expect(sessions.active_sessions[0]).toMatchObject({
      id: "sess-current",
      current: true,
      ip: "203.0.113.10",
    });
    expect(sessions.previous_sessions).toHaveLength(1);
    expect(sessions.previous_sessions[0]).toMatchObject({
      id: "sess-old",
      current: false,
      revoked_reason: "signed_out",
    });
    expect(sessions.pagination).toEqual({
      page: 2,
      limit: 5,
      total_items: 2,
      total_pages: 1,
      has_next_page: false,
      has_prev_page: true,
    });
  });

  it("signOut ends the session and resets the api cache", async () => {
    const { store } = testServer;
    store.dispatch(tokenIssued("cached-token"));
    await store
      .dispatch(authApi.endpoints.getSessions.initiate({ page: 1, limit: 10 }))
      .unwrap();

    // The cached sessions query registered its "Sessions" provided tag.
    expect(Object.keys(providedGraph(store).tags)).toContain("Sessions");
    expect(
      Object.keys(providedGraph(store).tags.Sessions ?? {}),
    ).not.toHaveLength(0);

    await store.dispatch(authApi.endpoints.signOut.initiate()).unwrap();

    // signOut fulfilled -> sessionEnded -> resetApiState listener chain runs
    // asynchronously; poll until both effects have landed.
    await vi.waitFor(() => {
      const state = store.getState();
      expect(state.session.status).toBe("anonymous");
      expect(state.session.accessToken).toBeNull();
    });
    await vi.waitFor(() => {
      expect(Object.keys(providedGraph(store).tags)).toHaveLength(0);
      expect(Object.keys(providedGraph(store).keys)).toHaveLength(0);
    });
  });

  it("changePassword invalidates the Sessions tag and refetches the cached query", async () => {
    const { store } = testServer;
    const sessionsRequests: string[] = [];
    const changePasswordBodies: Array<Record<string, unknown>> = [];
    testServer.server.use(
      http.get(`${API_BASE_URL}/auth/sessions`, ({ request }) => {
        sessionsRequests.push(request.url);
        return HttpResponse.json(envelope(sessionsMetadata(1, 10)));
      }),
      http.post(`${API_BASE_URL}/auth/change-password`, async ({ request }) => {
        changePasswordBodies.push(
          (await request.json()) as Record<string, unknown>,
        );
        return HttpResponse.json(envelope(null));
      }),
    );

    await store
      .dispatch(authApi.endpoints.getSessions.initiate({ page: 1, limit: 10 }))
      .unwrap();
    expect(sessionsRequests).toHaveLength(1);

    await store
      .dispatch(
        authApi.endpoints.changePassword.initiate({
          current_password: "old-password",
          new_password: "new-password",
        }),
      )
      .unwrap();
    expect(changePasswordBodies).toEqual([
      { current_password: "old-password", new_password: "new-password" },
    ]);

    // changePassword invalidatesTags: ["Sessions", "Profile"]; the still-
    // subscribed sessions query must be refetched through MSW again.
    await vi.waitFor(() => {
      expect(sessionsRequests).toHaveLength(2);
    });
  });
});
