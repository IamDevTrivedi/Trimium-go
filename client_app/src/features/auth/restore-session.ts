import { createAsyncThunk } from "@reduxjs/toolkit";
import { type RefreshOutcome, refreshAccessToken } from "@/lib/api/http";
import { sessionEnded, tokenIssued } from "./session-slice";

export const restoreSession = createAsyncThunk(
  "session/restore",
  async (_, { dispatch }): Promise<RefreshOutcome> => {
    const outcome = await refreshAccessToken();
    if (outcome.outcome === "renewed")
      dispatch(tokenIssued(outcome.accessToken));
    else if (outcome.outcome === "ended") dispatch(sessionEnded());
    return outcome;
  },
);
