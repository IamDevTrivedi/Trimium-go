import { describe, expect, it } from "vitest";
import {
  firstNameRequiredMessage,
  firstNameValidationMessage,
  isValidName,
  lastNameRequiredMessage,
  lastNameValidationMessage,
  MAX_NAME_LENGTH,
  MIN_NAME_LENGTH,
} from "@/lib/validation/name";

// U+10400 DESERET CAPITAL LETTER LONG I: a \p{L} letter stored as a
// surrogate pair, so codepoint and UTF-16 counting disagree for it.
const ASTRAL_LETTER = "𐐀";

describe("isValidName", () => {
  it.each([
    { name: "Ada", expected: true, note: "plain letters" },
    { name: "A", expected: true, note: "single letter meets the minimum" },
    { name: "", expected: false, note: "empty" },
    { name: "a".repeat(50), expected: true, note: "maximum length" },
    { name: "a".repeat(51), expected: false, note: "one past the maximum" },
    { name: "Ada Lovelace", expected: true, note: "internal space" },
    { name: "Anne-Marie", expected: true, note: "hyphen separator" },
    { name: "O'Brien", expected: true, note: "apostrophe separator" },
    { name: "Ádám", expected: true, note: "accented letters are letters" },
    {
      name: "A\u0301da",
      expected: true,
      note: "combining mark attaches to a letter",
    },
    { name: "\u0301", expected: false, note: "a mark alone is not a letter" },
    { name: " Ada", expected: false, note: "leading space is not trimmed" },
    { name: "Ada ", expected: false, note: "trailing space is not trimmed" },
    { name: "  ", expected: false, note: "whitespace trims to the empty name" },
    { name: " ", expected: false, note: "single space" },
    { name: "-", expected: false, note: "separator without a letter" },
    { name: "'", expected: false, note: "apostrophe without a letter" },
    { name: "Ada1", expected: false, note: "digit" },
    { name: "12345", expected: false, note: "digits only" },
    { name: "Ada!", expected: false, note: "symbol" },
    { name: "Ada_Ing", expected: false, note: "underscore is not a separator" },
  ])("$note -> $expected", ({ name, expected }) => {
    expect(isValidName(name)).toBe(expected);
  });

  describe("length bounds count codepoints", () => {
    it("measures the astral letter as one codepoint but two UTF-16 units", () => {
      expect(ASTRAL_LETTER.length).toBe(2);
      expect(Array.from(ASTRAL_LETTER).length).toBe(1);
    });

    it("accepts 50 astral letters even though they span 100 UTF-16 units", () => {
      const fifty = ASTRAL_LETTER.repeat(50);
      expect(fifty.length).toBe(100);
      expect(Array.from(fifty)).toHaveLength(MAX_NAME_LENGTH);
      expect(isValidName(fifty)).toBe(true);
    });

    it("rejects 51 astral letters", () => {
      expect(isValidName(ASTRAL_LETTER.repeat(51))).toBe(false);
    });
  });

  describe("copy", () => {
    it("exports the documented bounds", () => {
      expect(MIN_NAME_LENGTH).toBe(1);
      expect(MAX_NAME_LENGTH).toBe(50);
    });

    it("returns the first-name messages verbatim", () => {
      expect(firstNameValidationMessage()).toBe(
        "First name must be 1-50 characters and contain only letters, spaces, hyphens and apostrophes",
      );
      expect(firstNameRequiredMessage()).toBe("Enter your first name.");
    });

    it("returns the last-name messages verbatim", () => {
      expect(lastNameValidationMessage()).toBe(
        "Last name must be 1-50 characters and contain only letters, spaces, hyphens and apostrophes",
      );
      expect(lastNameRequiredMessage()).toBe("Enter your last name.");
    });
  });
});
