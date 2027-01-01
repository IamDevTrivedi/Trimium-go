import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useDebouncedValue } from "@/hooks/use-debounced-value";

const DELAY_MS = 300;

function renderDebouncedValue(initialValue: string) {
  return renderHook(
    ({ value }: { value: string }) => useDebouncedValue(value, DELAY_MS),
    { initialProps: { value: initialValue } },
  );
}

describe("useDebouncedValue", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("returns the initial value immediately", () => {
    const { result } = renderDebouncedValue("a");
    expect(result.current).toBe("a");
  });

  it("keeps the previous value until the full delay has elapsed", () => {
    const { result, rerender } = renderDebouncedValue("a");

    rerender({ value: "b" });
    act(() => {
      vi.advanceTimersByTime(DELAY_MS - 1);
    });
    expect(result.current).toBe("a");

    act(() => {
      vi.advanceTimersByTime(1);
    });
    expect(result.current).toBe("b");
  });

  it("restarts the timer on every change, so only the last value lands", () => {
    const { result, rerender } = renderDebouncedValue("a");

    rerender({ value: "b" });
    act(() => {
      vi.advanceTimersByTime(DELAY_MS / 2);
    });
    rerender({ value: "c" });
    act(() => {
      vi.advanceTimersByTime(DELAY_MS / 2);
    });
    // Half a delay after the last change nothing has settled yet: the
    // contract is last-wins, and "b" never arrives.
    expect(result.current).toBe("a");

    act(() => {
      vi.advanceTimersByTime(DELAY_MS / 2);
    });
    expect(result.current).toBe("c");
  });
});
