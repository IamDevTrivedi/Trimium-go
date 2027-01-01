import { act, renderHook } from "@testing-library/react";
import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  type Mock,
  vi,
} from "vitest";
import { useIsMobile } from "@/hooks/use-mobile";

// useIsMobile queries (max-width: 767px), i.e. below the 768px breakpoint.
const MOBILE_QUERY = "(max-width: 767px)";
const DESKTOP_WIDTH = 1024;
const MOBILE_WIDTH = 375;

type ChangeListener = (event: { matches: boolean }) => void;

type MatchMediaStub = {
  matchMedia: Mock;
  addEventListener: Mock;
  removeEventListener: Mock;
  fireChange: (matches: boolean) => void;
};

// jsdom ships a stub matchMedia whose listeners can never fire, so the test
// installs a controllable registry in its place.
function installMatchMediaStub(): MatchMediaStub {
  const listeners = new Set<ChangeListener>();
  const addEventListener = vi.fn((_type: string, listener: ChangeListener) => {
    listeners.add(listener);
  });
  const removeEventListener = vi.fn(
    (_type: string, listener: ChangeListener) => {
      listeners.delete(listener);
    },
  );
  const mediaQueryList = {
    media: MOBILE_QUERY,
    matches: false,
    addEventListener,
    removeEventListener,
    addListener: vi.fn(),
    removeListener: vi.fn(),
    dispatchEvent: vi.fn(() => true),
  };
  const matchMedia = vi.fn(() => mediaQueryList);
  vi.stubGlobal("matchMedia", matchMedia);

  return {
    matchMedia,
    addEventListener,
    removeEventListener,
    fireChange(matches: boolean) {
      for (const listener of listeners) {
        listener({ matches });
      }
    },
  };
}

function setViewportWidth(width: number): void {
  Object.defineProperty(window, "innerWidth", {
    configurable: true,
    writable: true,
    value: width,
  });
}

describe("useIsMobile", () => {
  beforeEach(() => {
    setViewportWidth(DESKTOP_WIDTH);
  });

  afterEach(() => {
    setViewportWidth(DESKTOP_WIDTH);
    vi.unstubAllGlobals();
  });

  it("reports a wide viewport as not mobile", () => {
    installMatchMediaStub();
    const { result } = renderHook(() => useIsMobile());
    expect(result.current).toBe(false);
  });

  it("subscribes to the breakpoint query with a change listener", () => {
    const stub = installMatchMediaStub();
    renderHook(() => useIsMobile());

    expect(stub.matchMedia).toHaveBeenCalledWith(MOBILE_QUERY);
    expect(stub.addEventListener).toHaveBeenCalledWith(
      "change",
      expect.any(Function),
    );
  });

  it("flips when the viewport crosses the breakpoint", () => {
    const stub = installMatchMediaStub();
    const { result } = renderHook(() => useIsMobile());
    expect(result.current).toBe(false);

    // The change handler reads window.innerWidth rather than event.matches,
    // so the viewport narrows before the change event fires.
    setViewportWidth(MOBILE_WIDTH);
    act(() => {
      stub.fireChange(true);
    });
    expect(result.current).toBe(true);

    setViewportWidth(DESKTOP_WIDTH);
    act(() => {
      stub.fireChange(false);
    });
    expect(result.current).toBe(false);
  });

  it("removes its change listener on unmount", () => {
    const stub = installMatchMediaStub();
    const { unmount } = renderHook(() => useIsMobile());

    const addedListener = stub.addEventListener.mock.calls[0][1];
    unmount();

    expect(stub.removeEventListener).toHaveBeenCalledWith(
      "change",
      addedListener,
    );
  });
});
