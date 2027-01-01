import { beforeEach, describe, expect, it, vi } from "vitest";
import { authApi } from "@/features/auth/api";
import { sessionExpired, tokenIssued } from "@/features/auth/session-slice";
import type { SignInResponse } from "@/features/auth/types";
import { api } from "@/lib/api/rtk-query";
import { makeStore, type RootState } from "@/lib/store/store";
import { toast } from "@/lib/toast";

// store.ts's session-expired listener shows a toast; every method the toast
// façade exposes is stubbed so any import in the module graph resolves.
vi.mock("@/lib/toast", () => ({
  toast: {
    add: vi.fn(),
    show: vi.fn(),
    success: vi.fn(),
    error: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    loading: vi.fn(),
    promise: vi.fn(),
    update: vi.fn(),
    close: vi.fn(),
  },
  toastInvalidForm: vi.fn(),
  toastApiError: vi.fn(),
}));

// RTKQ mutations share a single fulfilled action type; endpoints are
// distinguished by meta.arg.endpointName. The endpoint matchers are plain
// predicates with no public type string, so each fixture is pinned against
// the real matcher before dispatching.
const FULFILLED_MUTATION = `${api.reducerPath}/executeMutation/fulfilled`;

function fulfilledMutation(endpointName: string, payload: unknown) {
  return {
    type: FULFILLED_MUTATION,
    payload,
    meta: {
      arg: { endpointName },
      requestId: "unit-test-request-id",
      requestStatus: "fulfilled",
    },
  };
}

const signInPayload: SignInResponse = {
  flow: "ACCESS_GRANTED",
  access_token: "tok",
};

function state(): RootState {
  return makeStore().getState();
}

// Listener effects are scheduled asynchronously; a macrotask tick lets any
// pending effects run before negative assertions.
async function flushListeners(): Promise<void> {
  await new Promise((resolve) => setTimeout(resolve, 0));
}

describe("makeStore", () => {
  it("starts with an unknown session and the api reducer mounted", () => {
    const initialState = state();
    expect(initialState.session.status).toBe("unknown");
    expect(initialState.session.accessToken).toBeNull();
    expect(initialState.api).toBeDefined();
  });
});

describe("store listeners", () => {
  beforeEach(() => {
    vi.mocked(toast.info).mockClear();
  });

  it.each([
    ["signIn", "signIn" as const],
    ["signInWithMfa", "signInWithMfa" as const],
  ])("%s fulfilled issues a token into the session", async (_name, endpoint) => {
    const store = makeStore();
    const action = fulfilledMutation(endpoint, signInPayload);
    expect(authApi.endpoints[endpoint].matchFulfilled(action)).toBe(true);
    store.dispatch(action);
    await vi.waitFor(() => {
      expect(store.getState().session.status).toBe("authenticated");
    });
    expect(store.getState().session.accessToken).toBe("tok");
  });

  it("does not issue a token when the sign-in response has none", async () => {
    const store = makeStore();
    const action = fulfilledMutation("signIn", {
      flow: "SHOW_MFA_PAGE",
    } satisfies SignInResponse);
    expect(authApi.endpoints.signIn.matchFulfilled(action)).toBe(true);
    store.dispatch(action);
    await flushListeners();
    expect(store.getState().session.status).toBe("unknown");
    expect(store.getState().session.accessToken).toBeNull();
  });

  it("signOut fulfilled ends the session", async () => {
    const store = makeStore();
    store.dispatch(tokenIssued("tok"));
    expect(store.getState().session.status).toBe("authenticated");
    const action = fulfilledMutation("signOut", null);
    expect(authApi.endpoints.signOut.matchFulfilled(action)).toBe(true);
    store.dispatch(action);
    await vi.waitFor(() => {
      expect(store.getState().session.status).toBe("anonymous");
    });
    expect(store.getState().session.accessToken).toBeNull();
  });

  it("sessionExpired ends the session and shows a signed-out toast", async () => {
    const store = makeStore();
    store.dispatch(tokenIssued("tok"));
    store.dispatch(sessionExpired());
    await vi.waitFor(() => {
      expect(store.getState().session.status).toBe("anonymous");
    });
    expect(store.getState().session.accessToken).toBeNull();
    expect(toast.info).toHaveBeenCalledWith({
      title: "Signed out",
      description: "Your session has ended. Sign in again.",
    });
  });
});
