import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import * as React from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useHighlightedCode } from "@/hooks/use-highlighted-code";

// Every test below runs against the real shiki-backed highlighter; the
// wrapper exists only so one test can push a rejection through the hook's
// catch branch, which no real input can produce.
const loadControl = vi.hoisted(() => ({ reject: false }));

vi.mock("@/lib/highlighter", async (importOriginal) => {
  const actual = await importOriginal<typeof import("@/lib/highlighter")>();
  return {
    ...actual,
    loadHighlighter: (language: string) =>
      loadControl.reject
        ? Promise.reject(new Error("highlighter unavailable"))
        : actual.loadHighlighter(language),
  };
});

// Vitest runs with `globals: false`, so RTL auto-cleanup never registers.
afterEach(cleanup);

beforeEach(() => {
  loadControl.reject = false;
});

/** Concatenate the text content of a plain or highlighted line. */
function nodeText(node: React.ReactNode): string {
  if (typeof node === "string" || typeof node === "number") {
    return String(node);
  }
  if (Array.isArray(node)) {
    return node.map(nodeText).join("");
  }
  if (React.isValidElement(node)) {
    const { children } = node.props as { children?: React.ReactNode };
    return nodeText(children ?? null);
  }
  return "";
}

/** One plain-text string per rendered line. */
function linesText(lines: React.ReactNode[]): string[] {
  return lines.map(nodeText);
}

/** A highlighted line is an array of token spans, a plain one a string. */
function isHighlightedLine(line: React.ReactNode): boolean {
  return Array.isArray(line);
}

function renderCode(value: string, language: string) {
  return renderHook(
    ({ value: code, language: lang }: { value: string; language: string }) =>
      useHighlightedCode(code, lang),
    { initialProps: { value, language } },
  );
}

// The first known-language test in the file pays for the shiki core, two
// themes and the tsx grammar, so it gets a generous budget.
const LOAD_TIMEOUT = 20_000;

describe("useHighlightedCode", () => {
  describe("unknown languages fall back to plain text lines", () => {
    it("splits the code on newlines and keeps the fallback after the load settles", async () => {
      const { result } = renderCode("const a = 1\nconst b = 2", "brainfuck");

      expect(result.current).toEqual(["const a = 1", "const b = 2"]);

      // loadHighlighter resolves null for languages that are not listed;
      // the null result must not break the plain-line fallback.
      await act(async () => {});
      expect(result.current).toEqual(["const a = 1", "const b = 2"]);
    });

    it("drops the trailing newline so it renders no extra empty line", () => {
      const { result } = renderCode("abc\ndef\n", "brainfuck");

      expect(result.current).toEqual(["abc", "def"]);
    });

    it("returns one empty line for the empty string", () => {
      const { result } = renderCode("", "brainfuck");

      expect(result.current).toEqual([""]);
    });
  });

  describe("known languages highlight the code", () => {
    it(
      "serves plain lines while loading, then highlighted lines",
      async () => {
        const { result } = renderCode("const a = 1", "tsx");

        // Before the effect resolves, the hook has no highlighter yet.
        expect(result.current).toEqual(["const a = 1"]);

        await waitFor(
          () => {
            expect(isHighlightedLine(result.current[0])).toBe(true);
          },
          { timeout: LOAD_TIMEOUT },
        );

        expect(linesText(result.current)).toEqual(["const a = 1"]);
      },
      LOAD_TIMEOUT,
    );

    it(
      "highlights every line of multi-line code, without the trailing newline",
      async () => {
        const { result } = renderCode("const a = 1\nconst b = 2\n", "tsx");

        await waitFor(
          () => {
            expect(isHighlightedLine(result.current[0])).toBe(true);
          },
          { timeout: LOAD_TIMEOUT },
        );

        expect(result.current).toHaveLength(2);
        expect(linesText(result.current)).toEqual([
          "const a = 1",
          "const b = 2",
        ]);
      },
      LOAD_TIMEOUT,
    );

    it(
      "re-highlights when the code changes",
      async () => {
        const { result, rerender } = renderCode("const a = 1", "tsx");

        await waitFor(
          () => {
            expect(isHighlightedLine(result.current[0])).toBe(true);
          },
          { timeout: LOAD_TIMEOUT },
        );

        rerender({ value: "const b = 2", language: "tsx" });
        expect(linesText(result.current)).toEqual(["const b = 2"]);
      },
      LOAD_TIMEOUT,
    );

    it(
      "streams appended lines and resets when an earlier line changes",
      async () => {
        const { result, rerender } = renderCode("const a = 1", "tsx");

        await waitFor(
          () => {
            expect(isHighlightedLine(result.current[0])).toBe(true);
          },
          { timeout: LOAD_TIMEOUT },
        );

        // Appending a newline feeds the new line to the tokenizer only.
        rerender({ value: "const a = 1\nconst b = 2", language: "tsx" });
        expect(linesText(result.current)).toEqual([
          "const a = 1",
          "const b = 2",
        ]);

        rerender({
          value: "const a = 1\nconst b = 2\nconst c = 3",
          language: "tsx",
        });
        expect(linesText(result.current)).toEqual([
          "const a = 1",
          "const b = 2",
          "const c = 3",
        ]);

        // Rewriting the first line invalidates everything tokenized so far.
        rerender({
          value: "const z = 9\nconst b = 2\nconst c = 3",
          language: "tsx",
        });
        expect(linesText(result.current)).toEqual([
          "const z = 9",
          "const b = 2",
          "const c = 3",
        ]);
      },
      LOAD_TIMEOUT,
    );

    it(
      "falls back to plain lines while a different language loads",
      async () => {
        const { result, rerender } = renderCode("const a = 1", "tsx");

        await waitFor(
          () => {
            expect(isHighlightedLine(result.current[0])).toBe(true);
          },
          { timeout: LOAD_TIMEOUT },
        );

        rerender({ value: '{"a":1}', language: "json" });
        // The loaded highlighter belongs to the old language, so the hook
        // serves plain lines until the json grammar finishes loading.
        expect(result.current).toEqual(['{"a":1}']);

        await waitFor(
          () => {
            expect(isHighlightedLine(result.current[0])).toBe(true);
          },
          { timeout: LOAD_TIMEOUT },
        );
        expect(linesText(result.current)).toEqual(['{"a":1}']);
      },
      LOAD_TIMEOUT,
    );

    it("keeps plain lines when loading the highlighter rejects", async () => {
      loadControl.reject = true;
      const { result } = renderCode("const a = 1", "tsx");

      expect(result.current).toEqual(["const a = 1"]);

      await act(async () => {});
      expect(result.current).toEqual(["const a = 1"]);
    });
  });
});
