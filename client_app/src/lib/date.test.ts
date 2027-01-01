import { describe, expect, it } from "vitest";
import { formatDateTime } from "@/lib/date";

// format() renders in the host timezone, so the inputs are built from local
// date components to keep the pinned enGB strings true in any timezone.
// Under UTC the epoch case is exactly formatDateTime(0).
describe("formatDateTime", () => {
  it("formats the epoch as an enGB date and 24-hour time", () => {
    const epoch = new Date(1970, 0, 1, 0, 0).getTime();
    expect(formatDateTime(epoch)).toBe("1 Jan 1970, 00:00");
  });

  it("formats a fixed morning in 2026", () => {
    const timestamp = new Date(2026, 0, 5, 9, 30).getTime();
    expect(formatDateTime(timestamp)).toBe("5 Jan 2026, 09:30");
  });

  it("formats an afternoon without padding the day or switching to 12-hour time", () => {
    const timestamp = new Date(2026, 10, 21, 15, 7).getTime();
    expect(formatDateTime(timestamp)).toBe("21 Nov 2026, 15:07");
  });
});
