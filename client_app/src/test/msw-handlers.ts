import { HttpResponse, http } from "msw";
import { config } from "@/config/env";
import type {
  CheckUsernameAvailabilityResponse,
  MfaInitResponse,
  MfaStateResponse,
  MfaVerifyResponse,
  SessionsResponse,
  SignInResponse,
} from "@/features/auth/types";

// Mirrors the axios `http` instance baseURL (src/lib/api/http.ts):
// config.backendUrl + "/api/v1".
export const API_BASE_URL = `${config.backendUrl.replace(/\/+$/, "")}/api/v1`;

// Server envelope shape, from server/internal/response/response.go:
// {"success": true, "timestamp": <epoch ms>, "msg": "<string>", "metadata": <T|null>}
export function envelope<T>(metadata: T, msg = "OK") {
  return { success: true, timestamp: Date.now(), msg, metadata };
}

export function errorEnvelope(msg: string) {
  return { success: false, timestamp: Date.now(), msg, metadata: null };
}

export const successfulSignIn: SignInResponse = {
  flow: "ACCESS_GRANTED",
  access_token: "test-access-token",
  device_name: "Integration test runner",
};

export const activeSession = {
  id: "sess-current",
  useragent: "msw-integration-test",
  ip: "203.0.113.10",
  geolocation: "Unknown",
  created_at: 1_764_000_000_000,
  last_active_at: 1_765_000_000_000,
  abs_expiry: 1_766_000_000_000,
  revoked_at: null,
  revoked_reason: null,
  current: true,
};

export const previousSession = {
  ...activeSession,
  id: "sess-old",
  current: false,
  revoked_at: 1_764_500_000_000,
  revoked_reason: "signed_out",
};

// Echoes the pagination params back so tests can prove the request carried
// them: the payload's pagination mirrors what the client actually sent.
export function sessionsMetadata(
  page: number,
  limit: number,
): SessionsResponse {
  return {
    active_sessions: [activeSession],
    previous_sessions: [previousSession],
    pagination: {
      page,
      limit,
      total_items: 2,
      total_pages: 1,
      has_next_page: false,
      has_prev_page: page > 1,
    },
  };
}

// One default handler per authApi endpoint (src/features/auth/api.ts), all
// speaking the server envelope. Tests override individual handlers with
// `server.use(...)` for per-test responses or request capture.
export const authHandlers = [
  http.post(`${API_BASE_URL}/auth/signin/common`, () =>
    HttpResponse.json(envelope(successfulSignIn)),
  ),
  http.post(`${API_BASE_URL}/auth/signin/with-mfa`, () =>
    HttpResponse.json(envelope(successfulSignIn)),
  ),
  http.post(`${API_BASE_URL}/auth/signout/me`, () =>
    HttpResponse.json(envelope(null)),
  ),
  http.post(`${API_BASE_URL}/auth/signout/email`, () =>
    HttpResponse.json(envelope(null)),
  ),
  http.post(`${API_BASE_URL}/auth/signup/init`, () =>
    HttpResponse.json(envelope(null)),
  ),
  http.post(`${API_BASE_URL}/auth/signup/verify`, () =>
    HttpResponse.json(envelope(null)),
  ),
  http.post(`${API_BASE_URL}/auth/signup/create`, () =>
    HttpResponse.json(envelope(null)),
  ),
  http.get(
    `${API_BASE_URL}/auth/signup/username-availability`,
    ({ request }) => {
      const username = new URL(request.url).searchParams.get("username") ?? "";
      const metadata: CheckUsernameAvailabilityResponse = {
        username,
        available: true,
      };
      return HttpResponse.json(envelope(metadata));
    },
  ),
  http.post(`${API_BASE_URL}/auth/reset-password/init`, () =>
    HttpResponse.json(envelope(null)),
  ),
  http.post(`${API_BASE_URL}/auth/reset-password/verify`, () =>
    HttpResponse.json(envelope(null)),
  ),
  http.post(`${API_BASE_URL}/auth/reset-password/complete`, () =>
    HttpResponse.json(envelope(null)),
  ),
  http.post(`${API_BASE_URL}/auth/mfa/forgot`, () =>
    HttpResponse.json(envelope(null)),
  ),
  http.post(`${API_BASE_URL}/auth/mfa/init`, () => {
    const metadata: MfaInitResponse = {
      secret: "JBSWY3DPEHPK3PXP",
      url: "otpauth://totp/Trimium:integration@example.com?secret=JBSWY3DPEHPK3PXP",
    };
    return HttpResponse.json(envelope(metadata));
  }),
  http.post(`${API_BASE_URL}/auth/mfa/verify`, () => {
    const metadata: MfaVerifyResponse = {
      recovery_codes: ["1234-5678", "2345-6789", "3456-7890"],
    };
    return HttpResponse.json(envelope(metadata));
  }),
  http.post(`${API_BASE_URL}/auth/mfa/off`, () =>
    HttpResponse.json(envelope({ turned_off: true })),
  ),
  http.post(`${API_BASE_URL}/auth/change-password`, () =>
    HttpResponse.json(envelope(null)),
  ),
  http.post(`${API_BASE_URL}/auth/signout/others`, () =>
    HttpResponse.json(envelope({ signed_out: 1 })),
  ),
  http.post(`${API_BASE_URL}/auth/signout/session`, () =>
    HttpResponse.json(envelope(null)),
  ),
  http.get(`${API_BASE_URL}/auth/sessions`, ({ request }) => {
    const params = new URL(request.url).searchParams;
    const page = Number(params.get("page") ?? "1");
    const limit = Number(params.get("limit") ?? "10");
    return HttpResponse.json(envelope(sessionsMetadata(page, limit)));
  }),
  http.get(`${API_BASE_URL}/auth/mfa/state`, () => {
    const metadata: MfaStateResponse = {
      mfa_enabled: true,
      device_name: "Integration test device",
    };
    return HttpResponse.json(envelope(metadata));
  }),
];
