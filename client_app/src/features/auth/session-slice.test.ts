import { describe, expect, it } from "vitest";
import {
  sessionSlice,
  type SessionState,
  sessionEnded,
  sessionExpired,
  sessionUnavailable,
  tokenIssued,
} from "./session-slice";

const reducer = sessionSlice.reducer;

const authenticated = (token = "t"): SessionState => ({
  status: "authenticated",
  accessToken: token,
});

const unavailable: SessionState = { status: "unavailable", accessToken: null };

describe("sessionSlice", () => {
  it("starts unknown with no access token", () => {
    expect(sessionSlice.getInitialState()).toEqual({
      status: "unknown",
      accessToken: null,
    });
  });

  it("tokenIssued authenticates and stores the token", () => {
    expect(reducer(undefined, tokenIssued("t"))).toEqual(authenticated("t"));
  });

  it.each([
    ["sessionEnded", sessionEnded],
    ["sessionExpired", sessionExpired],
  ])("%s ends an authenticated session", (_name, action) => {
    expect(reducer(authenticated("t"), action())).toEqual({
      status: "anonymous",
      accessToken: null,
    });
  });

  it.each([
    ["sessionEnded", sessionEnded],
    ["sessionExpired", sessionExpired],
  ])("%s ends an unavailable session", (_name, action) => {
    expect(reducer(unavailable, action())).toEqual({
      status: "anonymous",
      accessToken: null,
    });
  });

  it("sessionUnavailable clears the token and flags the session unavailable", () => {
    expect(reducer(authenticated("t"), sessionUnavailable())).toEqual(
      unavailable,
    );
  });
});

describe("session selectors", () => {
  const states: SessionState[] = [
    { status: "unknown", accessToken: null },
    { status: "authenticated", accessToken: "t" },
    { status: "anonymous", accessToken: null },
    { status: "unavailable", accessToken: null },
  ];

  // Slice selectors are wrapped to read the slice off the root state, so
  // each case is exercised through the { session: ... } shape makeStore
  // produces.

  it("selectSessionStatus mirrors the status", () => {
    for (const state of states) {
      expect(
        sessionSlice.selectors.selectSessionStatus({ session: state }),
      ).toBe(state.status);
    }
  });

  it("selectIsAuthenticated is true only when authenticated", () => {
    for (const state of states) {
      expect(
        sessionSlice.selectors.selectIsAuthenticated({ session: state }),
      ).toBe(state.status === "authenticated");
    }
  });

  it("selectIsSessionUnknown is true only when unknown", () => {
    for (const state of states) {
      expect(
        sessionSlice.selectors.selectIsSessionUnknown({ session: state }),
      ).toBe(state.status === "unknown");
    }
  });
});
