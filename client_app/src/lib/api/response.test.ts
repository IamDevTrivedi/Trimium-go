import { AxiosError, CanceledError, type AxiosResponse } from "axios";
import { describe, expect, it } from "vitest";
import { toApiError, unwrapEnvelope, type ApiError } from "@/lib/api/response";

// Mirrors the private MESSAGES table in src/lib/api/response.ts; it is not
// exported, so the expected strings are pinned here.
const MESSAGES = {
  network: "You appear to be offline. Check your connection and try again.",
  timeout: "The server took too long to respond. Try again.",
  cancelled: "The request was cancelled.",
  protocol: "The server sent a response that could not be read. Try again.",
} as const;

const PROTOCOL_ERROR = {
  name: "ApiError",
  kind: "protocol",
  message: MESSAGES.protocol,
  status: null,
  timestamp: null,
  retryAfterSeconds: null,
} as const;

// The AxiosError constructor only reads the fields below off its response
// argument (via errorFromResponse), so a partial object is enough.
function httpError(
  status: number,
  data: unknown,
  headers: Record<string, string> = {},
): AxiosError {
  const response = { status, data, headers } as unknown as AxiosResponse;
  return new AxiosError(
    `Request failed with status ${status}.`,
    undefined,
    undefined,
    undefined,
    response,
  );
}

function transportError(code: string): AxiosError {
  return new AxiosError("Request failed", code);
}

function thrownBy(fn: () => unknown): unknown {
  try {
    fn();
  } catch (error) {
    return error;
  }
  throw new Error("expected the call to throw");
}

describe("toApiError", () => {
  describe("HTTP responses", () => {
    it("maps a 500 with a failure envelope to the envelope's message and timestamp", () => {
      const error = httpError(500, {
        success: false,
        timestamp: 1,
        msg: "boom",
        metadata: null,
      });
      expect(toApiError(error)).toEqual({
        name: "ApiError",
        kind: "http",
        message: "boom",
        status: 500,
        timestamp: 1,
        retryAfterSeconds: null,
      });
    });

    it("parses Retry-After on a 429 into retryAfterSeconds", () => {
      const error = httpError(429, null, { "retry-after": "30" });
      expect(toApiError(error)).toEqual({
        name: "ApiError",
        kind: "http",
        message: "Rate limit exceeded. Try again in 30 seconds.",
        status: 429,
        timestamp: null,
        retryAfterSeconds: 30,
      });
    });

    it("trims whitespace around the Retry-After header before parsing it", () => {
      const error = httpError(429, null, { "retry-after": "  30  " });
      expect(toApiError(error)).toEqual({
        name: "ApiError",
        kind: "http",
        message: "Rate limit exceeded. Try again in 30 seconds.",
        status: 429,
        timestamp: null,
        retryAfterSeconds: 30,
      });
    });

    it("falls back to the generic http message when a 429 has no Retry-After header", () => {
      // No header means retryAfterSeconds is NaN, so the 429 branch is
      // skipped and the generic http branch runs with no envelope.
      const error = httpError(429, null);
      expect(toApiError(error)).toEqual({
        name: "ApiError",
        kind: "http",
        message: "Request failed with status 429.",
        status: 429,
        timestamp: null,
        retryAfterSeconds: null,
      });
    });

    it("uses the envelope message when a 429 has a non-numeric Retry-After", () => {
      // NaN retry-after skips the 429 branch; the generic http branch then
      // prefers the failure envelope's msg over the status-based message.
      const error = httpError(
        429,
        { success: false, timestamp: 5, msg: "Slow down", metadata: null },
        { "retry-after": "soon" },
      );
      expect(toApiError(error)).toEqual({
        name: "ApiError",
        kind: "http",
        message: "Slow down",
        status: 429,
        timestamp: 5,
        retryAfterSeconds: null,
      });
    });

    it("uses the generic http message for a non-envelope body", () => {
      const error = httpError(500, "Internal Server Error");
      expect(toApiError(error)).toEqual({
        name: "ApiError",
        kind: "http",
        message: "Request failed with status 500.",
        status: 500,
        timestamp: null,
        retryAfterSeconds: null,
      });
    });

    it("ignores a success envelope body when mapping an http error", () => {
      // errorFromResponse only reads envelopes where success is false.
      const error = httpError(502, {
        success: true,
        timestamp: 9,
        msg: "ignored",
        metadata: null,
      });
      expect(toApiError(error)).toEqual({
        name: "ApiError",
        kind: "http",
        message: "Request failed with status 502.",
        status: 502,
        timestamp: null,
        retryAfterSeconds: null,
      });
    });
  });

  describe("transport, cancellation and fallback routing", () => {
    it("maps a CanceledError to kind cancelled before any axios handling", () => {
      expect(toApiError(new CanceledError("canceled"))).toEqual({
        name: "ApiError",
        kind: "cancelled",
        message: MESSAGES.cancelled,
        status: null,
        timestamp: null,
        retryAfterSeconds: null,
      });
    });

    it("maps ECONNABORTED without a response to kind timeout", () => {
      expect(toApiError(transportError(AxiosError.ECONNABORTED))).toEqual({
        name: "ApiError",
        kind: "timeout",
        message: MESSAGES.timeout,
        status: null,
        timestamp: null,
        retryAfterSeconds: null,
      });
    });

    it("maps ETIMEDOUT without a response to kind timeout", () => {
      expect(toApiError(transportError(AxiosError.ETIMEDOUT))).toEqual({
        name: "ApiError",
        kind: "timeout",
        message: MESSAGES.timeout,
        status: null,
        timestamp: null,
        retryAfterSeconds: null,
      });
    });

    it("maps ERR_NETWORK without a response to kind network", () => {
      expect(toApiError(transportError(AxiosError.ERR_NETWORK))).toEqual({
        name: "ApiError",
        kind: "network",
        message: MESSAGES.network,
        status: null,
        timestamp: null,
        retryAfterSeconds: null,
      });
    });

    it("falls back to kind protocol for a plain Error", () => {
      expect(toApiError(new Error("x"))).toEqual(PROTOCOL_ERROR);
    });

    it.each([
      { value: null, label: "null" },
      { value: undefined, label: "undefined" },
    ])("falls back to kind protocol for $label", ({ value }) => {
      expect(toApiError(value)).toEqual(PROTOCOL_ERROR);
    });

    it("returns an existing ApiError unchanged by reference", () => {
      const existing: ApiError = {
        name: "ApiError",
        kind: "http",
        message: "boom",
        status: 418,
        timestamp: 7,
        retryAfterSeconds: null,
      };
      expect(toApiError(existing)).toBe(existing);
    });
  });
});

describe("unwrapEnvelope", () => {
  it("returns the metadata object of a success envelope", () => {
    const body = { success: true, timestamp: 1, msg: "ok", metadata: { x: 1 } };
    expect(unwrapEnvelope(body)).toEqual({ x: 1 });
  });

  it("returns null for a success envelope with null metadata", () => {
    const body = { success: true, timestamp: 1, msg: "ok", metadata: null };
    expect(unwrapEnvelope(body)).toBe(null);
  });

  it("throws the protocol ApiError for a failure envelope regardless of HTTP status", () => {
    // unwrapEnvelope inspects body.success, never the HTTP status, so a
    // 200-carried failure envelope is still a protocol error.
    const thrown = thrownBy(() =>
      unwrapEnvelope({
        success: false,
        timestamp: 1,
        msg: "boom",
        metadata: null,
      }),
    );
    expect(thrown).toEqual(PROTOCOL_ERROR);
  });

  it.each([
    { body: null, label: "null" },
    { body: [], label: "an array" },
    { body: {}, label: "an object without success" },
    { body: "envelope", label: "a string" },
    { body: 42, label: "a number" },
    {
      body: { success: "true", timestamp: 1, msg: "ok", metadata: {} },
      label: "a non-boolean success",
    },
  ])("throws the protocol ApiError for $label", ({ body }) => {
    expect(thrownBy(() => unwrapEnvelope(body))).toEqual(PROTOCOL_ERROR);
  });
});
