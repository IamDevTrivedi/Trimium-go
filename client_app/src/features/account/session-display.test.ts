import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  formatSessionLocation,
  formatSessionRelativeTime,
} from "@/features/account/session-display";
import type { Session } from "@/features/auth/types";

describe("formatSessionRelativeTime", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date(2026, 5, 15, 12, 0, 0));
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("renders a timestamp seconds in the past", () => {
    expect(formatSessionRelativeTime(Date.now() - 10_000)).toBe(
      "less than a minute ago",
    );
  });

  it("renders a timestamp just under a minute in the past", () => {
    // Pinned from date-fns v4 enGB formatDistanceToNow output; the brief
    // guessed "about 1 minute ago", but 50s renders as "1 minute ago".
    expect(formatSessionRelativeTime(Date.now() - 50_000)).toBe("1 minute ago");
  });

  it("renders a timestamp minutes in the past", () => {
    expect(formatSessionRelativeTime(Date.now() - 90_000)).toBe(
      "2 minutes ago",
    );
  });

  it("renders a timestamp about an hour in the past", () => {
    expect(formatSessionRelativeTime(Date.now() - 3_600_000)).toBe(
      "about 1 hour ago",
    );
  });

  it("clamps a future timestamp to now instead of showing a future date", () => {
    expect(formatSessionRelativeTime(Date.now() + 60_000)).toBe(
      "less than a minute ago",
    );
  });
});

describe("formatSessionLocation", () => {
  const session: Session = {
    id: "session-1",
    useragent: "Mozilla/5.0 (Test Agent)",
    ip: "1.2.3.4",
    geolocation: "Mumbai, IN",
    created_at: 0,
    last_active_at: 0,
    abs_expiry: 0,
    revoked_at: null,
    revoked_reason: null,
    current: true,
  };

  it("joins geolocation and ip with a middle dot", () => {
    expect(formatSessionLocation(session)).toBe("Mumbai, IN · 1.2.3.4");
  });
});
