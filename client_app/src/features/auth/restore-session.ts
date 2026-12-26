import { createAsyncThunk } from "@reduxjs/toolkit";
import { type RefreshOutcome, refreshAccessToken } from "@/lib/api/http";
import {
  type SessionState,
  sessionEnded,
  sessionUnavailable,
  tokenIssued,
} from "./session-slice";

export const restoreSession = createAsyncThunk<
  RefreshOutcome,
  void,
  { state: { session: SessionState } }
>("session/restore", async (_, { dispatch, getState }) => {
  const outcome = await refreshAccessToken();
  if (getState().session.status !== "unknown") return outcome;
  if (outcome.outcome === "renewed") dispatch(tokenIssued(outcome.accessToken));
  else if (outcome.outcome === "ended") dispatch(sessionEnded());
  else dispatch(sessionUnavailable());
  return outcome;
});
