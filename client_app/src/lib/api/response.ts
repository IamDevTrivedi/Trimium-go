import type { AxiosResponse } from "axios";
import { AxiosError, isAxiosError, isCancel } from "axios";

export type Envelope<T> = {
  success: boolean;
  timestamp: number;
  msg: string;
  metadata: T | null;
};

export type ApiErrorKind =
  | "http"
  | "network"
  | "timeout"
  | "cancelled"
  | "protocol";

export type ApiError = {
  name: "ApiError";
  kind: ApiErrorKind;
  message: string;
  status: number | null;
  timestamp: number | null;
  retryAfterSeconds: number | null;
};

const MESSAGES = {
  network: "You appear to be offline. Check your connection and try again.",
  timeout: "The server took too long to respond. Try again.",
  cancelled: "The request was cancelled.",
  protocol: "The server sent a response that could not be read. Try again.",
} as const;

function apiError(
  kind: ApiErrorKind,
  message: string,
  details: Partial<ApiError> = {},
): ApiError {
  return {
    name: "ApiError",
    kind,
    message,
    status: null,
    timestamp: null,
    retryAfterSeconds: null,
    ...details,
  };
}

function isEnvelope(value: unknown): value is Envelope<unknown> {
  return (
    typeof value === "object" &&
    value !== null &&
    "success" in value &&
    typeof value.success === "boolean"
  );
}

function isApiError(value: unknown): value is ApiError {
  return (
    typeof value === "object" &&
    value !== null &&
    "name" in value &&
    value.name === "ApiError"
  );
}

function errorFromResponse(response: AxiosResponse): ApiError {
  const envelope =
    isEnvelope(response.data) && !response.data.success ? response.data : null;
  const details = {
    status: response.status,
    timestamp: envelope?.timestamp ?? null,
  };
  const retryAfterHeader = String(response.headers["retry-after"] ?? "").trim();
  const retryAfterSeconds =
    retryAfterHeader === "" ? Number.NaN : Number(retryAfterHeader);

  if (response.status === 429 && Number.isFinite(retryAfterSeconds)) {
    return apiError(
      "http",
      `Rate limit exceeded. Try again in ${retryAfterSeconds} seconds.`,
      {
        ...details,
        retryAfterSeconds,
      },
    );
  }
  return apiError(
    "http",
    envelope?.msg || `Request failed with status ${response.status}.`,
    details,
  );
}

export function toApiError(error: unknown): ApiError {
  if (isApiError(error)) return error;
  if (isCancel(error)) return apiError("cancelled", MESSAGES.cancelled);
  if (!isAxiosError(error)) return apiError("protocol", MESSAGES.protocol);
  if (error.response) return errorFromResponse(error.response);

  const timedOut =
    error.code === AxiosError.ECONNABORTED ||
    error.code === AxiosError.ETIMEDOUT;
  return apiError(
    timedOut ? "timeout" : "network",
    timedOut ? MESSAGES.timeout : MESSAGES.network,
  );
}

export function unwrapEnvelope<T>(body: unknown): T {
  if (!isEnvelope(body) || !body.success)
    throw apiError("protocol", MESSAGES.protocol);
  return body.metadata as T;
}
