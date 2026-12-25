import type { BaseQueryFn } from "@reduxjs/toolkit/query";
import { createApi } from "@reduxjs/toolkit/query/react";
import type { AxiosRequestConfig } from "axios";
import { http } from "./http";
import { type ApiError, toApiError, unwrapEnvelope } from "./response";

type HttpArgs = Pick<AxiosRequestConfig, "url" | "method" | "params" | "data">;

const httpBaseQuery: BaseQueryFn<HttpArgs, unknown, ApiError> = async (
  args,
  { signal },
) => {
  try {
    const response = await http.request({ ...args, signal });
    return { data: unwrapEnvelope(response.data) };
  } catch (error) {
    return { error: toApiError(error) };
  }
};

export const api = createApi({
  baseQuery: httpBaseQuery,
  reducerPath: "api",
  endpoints: () => ({}),
});
