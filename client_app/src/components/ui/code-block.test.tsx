import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { CodeBlockContent } from "@/components/ui/code-block";
import { splitCodeLines } from "@/components/ui/code-block-lines";

// Vitest runs with `globals: false`, so RTL auto-cleanup never registers.
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

function renderedLines(container: HTMLElement) {
  return [
    ...container.querySelectorAll<HTMLElement>('[data-slot="code-block-line"]'),
  ];
}

describe("splitCodeLines", () => {
  it("splits on newlines and drops one trailing newline", () => {
    expect(splitCodeLines("a\nb\n")).toEqual([
      { lineKey: "0:a", line: "a" },
      { lineKey: "2:b", line: "b" },
    ]);
  });

  it("round-trips the source text when lines are joined back", () => {
    const code = "const a = 1;\n\n// done\n";
    const parts = splitCodeLines(code);
    expect(parts.map(({ line }) => line).join("\n")).toBe(
      code.replace(/\n$/, ""),
    );
  });

  it("gives repeated lines unique offset-prefixed keys", () => {
    const parts = splitCodeLines("x\nx");
    expect(parts).toHaveLength(2);
    expect(parts.map(({ line }) => line)).toEqual(["x", "x"]);
    expect(new Set(parts.map(({ lineKey }) => lineKey)).size).toBe(2);
    expect(parts.map(({ lineKey }) => lineKey)).toEqual(["0:x", "2:x"]);
  });

  it("keys every line by its offset-then-content prefix, empty lines included", () => {
    expect(splitCodeLines("a\n\nb").map(({ lineKey }) => lineKey)).toEqual([
      "0:a",
      "2:",
      "3:b",
    ]);
  });
});

describe("CodeBlockContent", () => {
  it("renders each source line as its own code-block-line element", () => {
    const { container } = render(
      <CodeBlockContent lineNumbers>{"a\nb\n"}</CodeBlockContent>,
    );

    const lines = renderedLines(container);
    expect(lines).toHaveLength(2);
    expect(lines[0]).toHaveTextContent("a");
    expect(lines[1]).toHaveTextContent("b");
  });

  it("renders duplicate lines as two elements without React unique-key warnings", () => {
    const consoleError = vi
      .spyOn(console, "error")
      .mockImplementation(() => {});
    const { container } = render(
      <CodeBlockContent lineNumbers>{"x\nx"}</CodeBlockContent>,
    );

    expect(renderedLines(container)).toHaveLength(2);

    const keyWarnings = consoleError.mock.calls.filter((call) =>
      call.some((arg) => String(arg).includes('unique "key"')),
    );
    expect(keyWarnings).toHaveLength(0);
  });

  it("derives the counter reset from startLine", () => {
    const { container } = render(
      <CodeBlockContent lineNumbers startLine={5}>
        {"a\nb\n"}
      </CodeBlockContent>,
    );

    const pre = container.querySelector<HTMLElement>(
      '[data-slot="code-block-content"]',
    );
    expect(pre).not.toBeNull();
    expect(pre?.style.counterReset).toBe("line 4");
  });

  it("passes non-string children through untouched instead of splitting", () => {
    const { container } = render(
      <CodeBlockContent lineNumbers>
        <span data-testid="raw-line">hi</span>
      </CodeBlockContent>,
    );

    const code = container.querySelector('[data-slot="code-block-code"]');
    expect(code).not.toBeNull();
    const raw = screen.getByTestId("raw-line");
    expect(code).toContainElement(raw);
    expect(renderedLines(container)).toHaveLength(0);
  });
});
