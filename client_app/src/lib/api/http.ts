import axios, {
  AxiosHeaders,
  type InternalAxiosRequestConfig,
  isAxiosError,
} from "axios";
import { config } from "@/config/env";
import { authBridge } from "./auth-bridge";
import { type Envelope, toApiError, unwrapEnvelope } from "./response";
import { singleFlight } from "./single-flight";

declare module "axios" {
  export interface AxiosRequestConfig {
    skipAuth?: boolean;
    renewed?: boolean;
  }
}

const API_PREFIX = "/api/v1";
const REFRESH_LOCK = "auth-refresh";
const REFRESH_URL = "/auth/refresh";
const REQUEST_TIMEOUT_MS = 15_000;

export const http = axios.create({
  baseURL: `${config.backendUrl.replace(/\/+$/, "")}${API_PREFIX}`,
  timeout: REQUEST_TIMEOUT_MS,
  withCredentials: true,
});

function replayWithToken(
  requestConfig: InternalAxiosRequestConfig,
  accessToken: string,
) {
  const headers = new AxiosHeaders(requestConfig.headers);
  headers.set("Authorization", `Bearer ${accessToken}`);
  return http.request({
    ...requestConfig,
    headers,
    renewed: true,
  });
}

export type RefreshOutcome =
  | { outcome: "renewed"; accessToken: string }
  | { outcome: "ended" }
  | { outcome: "unavailable" };

export function refreshAccessToken(): Promise<RefreshOutcome> {
  return singleFlight(REFRESH_LOCK, async (): Promise<RefreshOutcome> => {
    try {
      const { data } = await http.post<Envelope<{ access_token: string }>>(
        REFRESH_URL,
        undefined,
        {
          skipAuth: true,
        },
      );
      const accessToken = unwrapEnvelope<{ access_token: string } | null>(
        data,
      )?.access_token;
      return typeof accessToken === "string" && accessToken.length > 0
        ? { outcome: "renewed", accessToken }
        : { outcome: "unavailable" };
    } catch (error) {
      return toApiError(error).status === 401
        ? { outcome: "ended" }
        : { outcome: "unavailable" };
    }
  });
}

http.interceptors.request.use((requestConfig) => {
  const accessToken = authBridge.getAccessToken();
  if (!requestConfig.skipAuth && accessToken) {
    requestConfig.headers.Authorization = `Bearer ${accessToken}`;
  }
  return requestConfig;
});

http.interceptors.response.use(undefined, async (error: unknown) => {
  if (!isAxiosError(error) || !error.config || error.config.skipAuth) {
    return Promise.reject(toApiError(error));
  }

  const requestConfig = error.config;
  const carriedAccessToken = requestConfig.headers.has("Authorization");
  const isExpired =
    error.response?.status === 401 &&
    carriedAccessToken &&
    !requestConfig.renewed;

  if (isExpired) {
    const currentToken = authBridge.getAccessToken();
    if (!currentToken) {
      return Promise.reject(toApiError(error));
    }

    if (
      requestConfig.headers.get("Authorization") !== `Bearer ${currentToken}`
    ) {
      return replayWithToken(requestConfig, currentToken);
    }

    const outcome = await refreshAccessToken();
    const latestToken = authBridge.getAccessToken();

    if (latestToken === currentToken) {
      if (outcome.outcome === "renewed") {
        authBridge.tokenIssued(outcome.accessToken);
        return replayWithToken(requestConfig, outcome.accessToken);
      }
      if (outcome.outcome === "ended") {
        authBridge.sessionExpired();
      }
      return Promise.reject(toApiError(error));
    }

    if (outcome.outcome === "renewed" && latestToken === outcome.accessToken) {
      return replayWithToken(requestConfig, outcome.accessToken);
    }
  }

  return Promise.reject(toApiError(error));
});
