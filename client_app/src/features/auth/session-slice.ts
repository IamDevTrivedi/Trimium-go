import { createSlice, type PayloadAction } from "@reduxjs/toolkit";

export type SessionStatus =
  | "unknown"
  | "authenticated"
  | "anonymous"
  | "unavailable";

export type SessionState = {
  status: SessionStatus;
  accessToken: string | null;
};

const initialState: SessionState = { status: "unknown", accessToken: null };

function endSession(state: SessionState) {
  state.accessToken = null;
  state.status = "anonymous";
}

export const sessionSlice = createSlice({
  name: "session",
  initialState,
  reducers: {
    tokenIssued(state, action: PayloadAction<string>) {
      state.accessToken = action.payload;
      state.status = "authenticated";
    },
    sessionEnded: endSession,
    sessionExpired: endSession,
    sessionUnavailable(state) {
      state.accessToken = null;
      state.status = "unavailable";
    },
  },
  selectors: {
    selectSessionStatus: (state) => state.status,
    selectIsAuthenticated: (state) => state.status === "authenticated",
    selectIsSessionUnknown: (state) => state.status === "unknown",
  },
});

export const { tokenIssued, sessionEnded, sessionExpired, sessionUnavailable } =
  sessionSlice.actions;
