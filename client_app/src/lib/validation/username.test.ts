import { describe, expect, it } from "vitest";
import {
  isValidUsername,
  MAX_USERNAME_LENGTH,
  MIN_USERNAME_LENGTH,
  usernameRequiredMessage,
  usernameValidationMessage,
} from "@/lib/validation/username";

describe("isValidUsername", () => {
  it.each([
    { username: "abc", expected: true, note: "minimum length" },
    { username: "ab", expected: false, note: "one below the minimum" },
    { username: "a".repeat(30), expected: true, note: "maximum length" },
    { username: "a".repeat(31), expected: false, note: "one past the maximum" },
    { username: "user_name", expected: true, note: "underscore is allowed" },
    { username: "User0", expected: true, note: "mixed case and digits" },
    { username: "123", expected: true, note: "digits only" },
    {
      username: "user-name",
      expected: false,
      note: "hyphen is not in the allowed pattern",
    },
    {
      username: "user.name",
      expected: false,
      note: "dot is not in the allowed pattern",
    },
    {
      username: "user name",
      expected: false,
      note: "space is not in the allowed pattern",
    },
    {
      username: " abc ",
      expected: false,
      note: "leading and trailing spaces are not trimmed",
    },
    {
      username: "abc ",
      expected: false,
      note: "trailing space is not trimmed",
    },
    {
      username: "Üser123",
      expected: false,
      note: "non-ASCII letters are not in the allowed pattern",
    },
    { username: "", expected: false, note: "empty" },
  ])("$note -> $expected", ({ username, expected }) => {
    expect(isValidUsername(username)).toBe(expected);
  });

  describe("length bounds count codepoints", () => {
    it("measures astral characters as one codepoint each", () => {
      expect("😀".length).toBe(2);
      expect(Array.from("😀".repeat(16)).length).toBe(16);
    });

    it("keeps 16 emoji (32 UTF-16 units) within the length bound", () => {
      // 16 codepoints is inside 3-30, so the length branch would pass even
      // though the raw string spans 32 UTF-16 units. The rejection observed
      // here comes from the ASCII pattern, not from the length check: the
      // allowed pattern is ASCII-only, so no astral input can ever separate
      // the two branches.
      const sixteenEmoji = "😀".repeat(16);
      expect(sixteenEmoji.length).toBe(32);
      expect(Array.from(sixteenEmoji).length).toBeLessThanOrEqual(
        MAX_USERNAME_LENGTH,
      );
      expect(isValidUsername(sixteenEmoji)).toBe(false);
    });
  });

  describe("copy", () => {
    it("exports the documented bounds", () => {
      expect(MIN_USERNAME_LENGTH).toBe(3);
      expect(MAX_USERNAME_LENGTH).toBe(30);
    });

    it("returns the validation message verbatim", () => {
      expect(usernameValidationMessage()).toBe(
        "Username must be 3-30 characters and contain only letters, numbers and underscores",
      );
    });

    it("returns the required-field copy", () => {
      expect(usernameRequiredMessage()).toBe("Enter a username.");
    });
  });
});
