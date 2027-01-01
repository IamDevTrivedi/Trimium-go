import { bench, describe } from "vitest";
import { isValidEmail } from "@/lib/validation/email";
import { isValidPassword } from "@/lib/validation/password";

// Bench inputs are module-scope consts so every iteration pays only the
// validator's own cost, never input construction.

// 128 code points hitting every password rule at once — uppercase,
// lowercase, number and special — at the MAX_PASSWORD_LENGTH boundary.
const STRONG_128 = "Aa1!".repeat(32);

// Subaddressed mailbox exercising the code-point scan, the alias check and
// the dot-atom pattern in a single input.
const ALIASED_EMAIL = "user+tag@sub.domain.example";

// Benches measure throughput, not results; accumulating into `sink` keeps the
// calls live for any tooling that would otherwise treat them as dead code.
let sink = 0;

describe("validation", () => {
  bench("isValidPassword 128-char strong password", () => {
    sink += isValidPassword(STRONG_128) ? 1 : 0;
  });

  bench("isValidEmail adversarial alias address", () => {
    sink += isValidEmail(ALIASED_EMAIL) ? 1 : 0;
  });
});

// Exported so `sink` is observably consumed.
export const validationBenchSink = sink;
