import type { SetupServer } from "msw/node";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, beforeEach } from "vitest";
import { type AppStore, makeStore } from "@/lib/store/store";
import { authHandlers } from "./msw-handlers";

export type TestServer = {
  // MSW server preloaded with every authApi default handler (see
  // msw-handlers.ts). Per-test overrides go through `server.use(...)` and are
  // wiped again by the afterEach hook registered here.
  readonly server: SetupServer;
  // A store for the CURRENT test: a fresh `makeStore()` is created in
  // beforeEach. Access it as `testServer.store` — do not destructure the
  // property, which would capture the store of whichever test ran first.
  readonly store: AppStore;
};

// Call once at the top level of an integration test file:
//
//   const testServer = createTestServer();
//
// The call registers the vitest lifecycle hooks on that file's suite: MSW
// listens from beforeAll with `onUnhandledRequest: "error"` so handler gaps
// fail loudly, handler overrides are reset after each test, and the server
// closes in afterAll. Each test also gets a pristine store, so RTK Query
// cache and session slice state never leak between tests.
//
// This module has no import-time side effects: as a vitest setupFile it runs
// before the test files, and hook registration must happen while the test
// file's suite is being collected, which is why the hooks live inside this
// factory rather than at module scope.
export function createTestServer(): TestServer {
  const server = setupServer(...authHandlers);
  let store = makeStore();

  beforeAll(() => {
    server.listen({ onUnhandledRequest: "error" });
  });

  beforeEach(() => {
    store = makeStore();
  });

  afterEach(() => {
    server.resetHandlers();
  });

  afterAll(() => {
    server.close();
  });

  return {
    server,
    get store() {
      return store;
    },
  };
}
