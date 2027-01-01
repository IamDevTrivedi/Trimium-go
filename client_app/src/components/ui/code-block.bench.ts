import { bench, describe } from "vitest";
import { splitCodeLines } from "@/components/ui/code-block-lines";

// 200 lines of JS-ish source, joined once at module scope so every iteration
// pays only splitCodeLines' own splitting and key-derivation cost.
const SOURCE_200_LINES = Array.from(
  { length: 200 },
  (_, index) =>
    `const item${index} = await loadItem(${index}); // payload ${index}`,
).join("\n");

// Benches measure throughput, not results; accumulating into `sink` keeps the
// calls live for any tooling that would otherwise treat them as dead code.
let sink = 0;

describe("code-block", () => {
  bench("splitCodeLines 200 lines of code", () => {
    sink += splitCodeLines(SOURCE_200_LINES).length;
  });
});

// Exported so `sink` is observably consumed.
export const codeBlockBenchSink = sink;
