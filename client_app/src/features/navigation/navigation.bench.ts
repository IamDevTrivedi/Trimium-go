import { bench, describe } from "vitest";
import { isSafeNextPath } from "@/features/navigation/navigation";

// The bench project runs in the node environment, so the guard's URL
// re-parse resolves candidates against its http://localhost fallback origin.

// Typical post-auth redirect target straight from the account navigation.
const TYPICAL_PATH = "/account/manage-sessions";

// 300-char non-ASCII path: worst case for the guard's per-code-unit scan,
// followed by a URL parse that percent-encodes the whole pathname.
const ADVERSARIAL_UNICODE_PATH = `/${"セッション管理".repeat(60)}`;

// Benches measure throughput, not results; accumulating into `sink` keeps the
// calls live for any tooling that would otherwise treat them as dead code.
let sink = 0;

describe("navigation", () => {
  bench("isSafeNextPath typical internal path", () => {
    sink += isSafeNextPath(TYPICAL_PATH) ? 1 : 0;
  });

  bench("isSafeNextPath adversarial long unicode path", () => {
    sink += isSafeNextPath(ADVERSARIAL_UNICODE_PATH) ? 1 : 0;
  });
});

// Exported so `sink` is observably consumed.
export const navigationBenchSink = sink;
