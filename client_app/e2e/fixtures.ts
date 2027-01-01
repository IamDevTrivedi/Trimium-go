import { test as base } from "@playwright/test";
import { mockSession } from "./helpers";

/**
 * `page` with the session-restore endpoint (POST /auth/refresh, dispatched on
 * every fresh page load by src/app/providers.tsx) mocked as anonymous by
 * default. Journeys that need an authenticated session re-register the route
 * with `mockSession(page, true)` — later routes take precedence.
 */
export const clientTest = base.extend({
  page: async ({ page }, use) => {
    await mockSession(page, false);
    await use(page);
  },
});
