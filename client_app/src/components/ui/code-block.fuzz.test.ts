import fc from "fast-check";
import { describe, expect, it } from "vitest";
import { splitCodeLines } from "@/components/ui/code-block-lines";

const NUM_RUNS = 100;

// Both shapes reach splitCodeLines: raw arbitrary strings (which may or may
// not contain newlines) and line-structured strings built by joining lines.
const codeArb = fc.oneof(
  fc.fullUnicodeString(),
  fc
    .array(fc.string({ maxLength: 20 }), { maxLength: 20 })
    .map((lines) => lines.join("\n")),
);

describe("splitCodeLines fuzz properties", () => {
  it("round-trips the source text into uniquely keyed lines", () => {
    fc.assert(
      fc.property(codeArb, (code) => {
        const parts = splitCodeLines(code);

        // Lines reassemble to the trailing-newline-stripped source.
        expect(parts.map((part) => part.line).join("\n")).toBe(
          code.replace(/\n$/, ""),
        );

        // Keys are the "offset:line" pairs of strictly increasing offsets,
        // so repeated line content still gets unique keys.
        const keys = parts.map((part) => part.lineKey);
        expect(new Set(keys).size).toBe(keys.length);

        for (const key of keys) {
          expect(key).toMatch(/^\d+:/);
        }
      }),
      { numRuns: NUM_RUNS },
    );
  });
});
