import { defineConfig, devices } from "@playwright/test";

export const E2E_BASE_URL = "http://localhost:3000";

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: true,
  reporter: [["list"], ["html", { open: "never" }]],
  use: {
    baseURL: E2E_BASE_URL,
    trace: "on-first-retry",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: "bun run start",
    url: E2E_BASE_URL,
    reuseExistingServer: true,
    timeout: 120_000,
    env: {
      // Keep these identical to the values used at `bun run build` time:
      // NEXT_PUBLIC_* values are baked into the client bundle at build time,
      // and the backend URL must equal the app origin so that page.route
      // interception of same-origin /api/v1/** requests works.
      NEXT_PUBLIC_FRONTEND_APP_URL: E2E_BASE_URL,
      NEXT_PUBLIC_FRONTEND_LANDER_URL: "http://localhost:3001",
      NEXT_PUBLIC_BACKEND_API_URL: E2E_BASE_URL,
    },
  },
});
