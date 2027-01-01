import { describe, expect, it } from "vitest";
import { WORKSPACES_ROUTE } from "@/features/auth/sign-in/routes";
import {
  APP_NAVIGATION_ITEMS,
  isSafeNextPath,
  type NavigationItemGroup,
  resolveNextPath,
} from "@/features/navigation/navigation";

// jsdom serves the app from http://localhost:3000, so the guard's `new URL`
// re-parse resolves candidate paths against that origin.

describe("isSafeNextPath", () => {
  describe("accepts safe internal paths", () => {
    it.each([
      ["/account", "a plain internal route"],
      ["/workspaces?x=1", "an internal route with a query string"],
      ["/signin-help", "a path that merely starts with an auth prefix"],
    ])("accepts %s (%s)", (value, _reason) => {
      expect(isSafeNextPath(value)).toBe(true);
    });
  });

  describe("rejects traversal and open-redirect inputs", () => {
    it.each<[string, string | null | undefined]>([
      ["null", null],
      ["undefined", undefined],
      ["the empty string", ""],
      ["leading whitespace", " /x"],
      ["trailing whitespace", "/x "],
      ["a protocol-relative origin", "//evil.com"],
      ["an absolute external URL", "http://x"],
      ["a backslash before the first slash", "\\/x"],
      ["a backslash inside the path", "/a\\b"],
      ["a NUL control character", "/a\u0000b"],
      ["a DEL control character", "/a\u007fb"],
      ["another control character", "/x\u0001y"],
    ])("rejects %s", (_label, value) => {
      expect(isSafeNextPath(value)).toBe(false);
    });
  });

  it('rejects the root path, which parses to a "/" pathname', () => {
    // Deviation from the plan: the plan listed "/" as accepted, but the
    // guard's explicit `parsed.pathname === "/"` check rejects it, so
    // resolveNextPath routes it to the workspaces fallback instead.
    expect(isSafeNextPath("/")).toBe(false);
  });
});

describe("resolveNextPath", () => {
  it("falls back to the workspaces route when the value is null", () => {
    expect(resolveNextPath(null)).toBe(WORKSPACES_ROUTE);
  });

  it("falls back to the workspaces route when the value is undefined", () => {
    expect(resolveNextPath(undefined)).toBe(WORKSPACES_ROUTE);
  });

  it("falls back to the workspaces route for unsafe values", () => {
    expect(resolveNextPath("//evil.com")).toBe(WORKSPACES_ROUTE);
    expect(resolveNextPath("/a\\b")).toBe(WORKSPACES_ROUTE);
    expect(resolveNextPath("/")).toBe(WORKSPACES_ROUTE);
  });

  it("passes safe values through untouched", () => {
    expect(resolveNextPath("/account")).toBe("/account");
    expect(resolveNextPath("/workspaces?x=1")).toBe("/workspaces?x=1");
  });
});

describe("APP_NAVIGATION_ITEMS", () => {
  it("uses unique ids", () => {
    const ids = APP_NAVIGATION_ITEMS.map((item) => item.id);
    expect(new Set(ids).size).toBe(ids.length);
  });

  it("gives every item a non-empty href", () => {
    for (const item of APP_NAVIGATION_ITEMS) {
      expect(item.href.length).toBeGreaterThan(0);
    }
  });

  it("uses only groups from the navigation union", () => {
    const groups: readonly NavigationItemGroup[] = [
      "go-to",
      "account",
      "external",
    ];
    for (const item of APP_NAVIGATION_ITEMS) {
      expect(groups).toContain(item.group);
    }
  });
});
