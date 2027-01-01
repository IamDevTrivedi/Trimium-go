import type { Page } from "@playwright/test";

/** Server response envelope for a successful payload. */
export const ENVELOPE = (metadata: unknown, msg = "OK") =>
  JSON.stringify({ success: true, timestamp: Date.now(), msg, metadata });

/** Server response envelope for a failure. */
export const ENVELOPE_ERROR = (msg: string) =>
  JSON.stringify({
    success: false,
    timestamp: Date.now(),
    msg,
    metadata: null,
  });

/**
 * Fulfill `${path}` under /api/v1 with a fixed body. Routes registered later
 * take precedence over earlier ones, so tests can override fixture defaults.
 */
export async function mockApi(
  page: Page,
  method: string,
  path: string,
  body: string,
  status = 200,
): Promise<void> {
  // Match on pathname, not a glob: glob patterns are matched against the full
  // URL including the query string, which would miss axios GET requests that
  // carry params (e.g. /auth/signup/username-availability?username=...).
  const pathname = `/api/v1${path}`;
  await page.route(
    (url) => url.pathname === pathname,
    (route) => {
      if (route.request().method() !== method) {
        return route.continue();
      }
      return route.fulfill({ status, contentType: "application/json", body });
    },
  );
}

/**
 * Mock the session-restore call every fresh page load makes
 * (POST /auth/refresh from src/features/auth/restore-session.ts).
 */
export async function mockSession(
  page: Page,
  authenticated: boolean,
): Promise<void> {
  if (authenticated) {
    await mockApi(
      page,
      "POST",
      "/auth/refresh",
      ENVELOPE({ access_token: "e2e-session-token" }),
    );
  } else {
    await mockApi(
      page,
      "POST",
      "/auth/refresh",
      ENVELOPE_ERROR("Session expired"),
      401,
    );
  }
}

/** POST /auth/signin/common granting access right away. */
export async function mockSignInSuccess(page: Page): Promise<void> {
  await mockApi(
    page,
    "POST",
    "/auth/signin/common",
    ENVELOPE({ flow: "ACCESS_GRANTED", access_token: "e2e-token" }),
  );
}

/** POST /auth/signin/common rejecting the credentials. */
export async function mockSignInInvalidCredentials(page: Page): Promise<void> {
  await mockApi(
    page,
    "POST",
    "/auth/signin/common",
    ENVELOPE_ERROR("Invalid email or password"),
    401,
  );
}

/** POST /auth/signin/common asking for a second factor (flow: SHOW_MFA_PAGE). */
export async function mockSignInMfaRequired(page: Page): Promise<void> {
  await mockApi(
    page,
    "POST",
    "/auth/signin/common",
    ENVELOPE({ flow: "SHOW_MFA_PAGE", device_name: "E2E Test Phone" }),
  );
}

/** POST /auth/signin/with-mfa granting access after the OTP check. */
export async function mockSignInWithMfaSuccess(page: Page): Promise<void> {
  await mockApi(
    page,
    "POST",
    "/auth/signin/with-mfa",
    ENVELOPE({ flow: "ACCESS_GRANTED", access_token: "e2e-mfa-token" }),
  );
}

/** Valid password per src/lib/validation/password.ts (10+, upper, lower, digit, special). */
export const VALID_PASSWORD = "E2eSup3rSecret!";

/**
 * AuthCard titles are rendered as <div data-slot="card-title">, not headings,
 * so they cannot be located with getByRole("heading", ...).
 */
export const cardTitle = (page: Page, title: string) =>
  page.locator('[data-slot="card-title"]', { hasText: title });

/** Fill the sign-in form on /signin/common with the given credentials. */
export async function fillSignInForm(
  page: Page,
  email: string,
  password: string,
): Promise<void> {
  // Role-scoped: getByLabel("Password") also matches the "Show password"
  // toggle button, and the visible label text is "Password*" (aria-hidden
  // asterisk), while the textbox's accessible name is exactly "Password".
  await page.getByRole("textbox", { name: "Email" }).fill(email);
  await page.getByRole("textbox", { name: "Password" }).fill(password);
}
