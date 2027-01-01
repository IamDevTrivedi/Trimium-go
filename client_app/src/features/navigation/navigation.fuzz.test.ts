import fc from "fast-check";
import { describe, expect, it } from "vitest";
import { isSafeNextPath } from "@/features/navigation/navigation";

const NUM_RUNS = 100;

// Characters whose UTF-16 code unit is <= 0x1f, equal to 0x7f (DEL) or equal
// to 0x5c (backslash) — every one must trip the guard's scan.
const injectionCharArb = fc.oneof(
  fc.integer({ min: 0x00, max: 0x1f }).map((code) => String.fromCharCode(code)),
  fc.constantFrom("\u007f", "\\"),
);

// Splices `ch` into `base` at a uniformly chosen index in 0..base.length;
// `slice` clamps the index, but the composed string always contains `ch`.
function injectionArb(baseArb: fc.Arbitrary<string>) {
  return fc
    .tuple(baseArb, injectionCharArb)
    .chain(([base, ch]) =>
      fc
        .nat(base.length)
        .map((index) => base.slice(0, index) + ch + base.slice(index)),
    );
}

describe("isSafeNextPath fuzz properties", () => {
  it("rejects any string with a control, DEL or backslash code unit spliced in", () => {
    fc.assert(
      fc.property(injectionArb(fc.fullUnicodeString()), (composed) => {
        expect(isSafeNextPath(composed)).toBe(false);
      }),
      { numRuns: NUM_RUNS },
    );
  });

  it("rejects slash-prefixed strings carrying an injected code unit", () => {
    const slashPrefixedArb = fc.string().map((raw) => `/${raw}`);

    fc.assert(
      fc.property(injectionArb(slashPrefixedArb), (composed) => {
        expect(isSafeNextPath(composed)).toBe(false);
      }),
      { numRuns: NUM_RUNS },
    );
  });

  it("accepts internal paths that are safe by construction", () => {
    // The guard accepts a path only when all of the following hold, so the
    // generator enforces each one:
    // - starts with exactly one "/" (first segment char is never "/"),
    // - equals its trim (alphabet has no whitespace),
    // - every code unit is printable, non-DEL, non-backslash ASCII,
    // - no "." anywhere, so URL parsing cannot collapse a dot-segment to
    //   the rejected "/" pathname,
    // - the first segment never equals an auth entry prefix (collisions are
    //   rewritten with an "x" prefix, which no prefix starts with).
    const authEntrySegments = [
      "signin",
      "signup",
      "reset-password",
      "mfa",
      "signout",
    ];
    const firstSegmentArb = fc
      .stringMatching(/^[A-Za-z0-9_-]{1,12}$/)
      .map((segment) =>
        authEntrySegments.includes(segment) ? `x${segment}` : segment,
      );
    const restCharArb = fc.constantFrom(
      ..."abcdefghijklmnopqrstuvwxyz",
      ..."ABCDEFGHIJKLMNOPQRSTUVWXYZ",
      ..."0123456789",
      ..."-_/?=&",
    );
    const safePathArb = fc
      .tuple(firstSegmentArb, fc.array(restCharArb, { maxLength: 20 }))
      .map(([segment, rest]) => `/${segment}${rest.join("")}`);

    fc.assert(
      fc.property(safePathArb, (path) => {
        expect(isSafeNextPath(path)).toBe(true);
      }),
      { numRuns: NUM_RUNS },
    );
  });

  it("only accepts paths that start with exactly one slash and equal their trim", () => {
    fc.assert(
      fc.property(fc.fullUnicodeString(), (value) => {
        if (isSafeNextPath(value)) {
          // Accepted paths are origin-internal single-slash paths: the
          // guard's own trim, prefix and "//" checks plus the parsed
          // pathname's rejection of "/" leave no other shape.
          expect(value.startsWith("/")).toBe(true);
          expect(value.startsWith("//")).toBe(false);
          expect(value === value.trim()).toBe(true);
          expect(value === "/").toBe(false);
        }
      }),
      { numRuns: NUM_RUNS },
    );
  });
});
