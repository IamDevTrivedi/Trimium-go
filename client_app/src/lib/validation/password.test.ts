import { describe, expect, it } from "vitest";
import {
  MAX_PASSWORD_LENGTH,
  MIN_PASSWORD_LENGTH,
  PASSWORD_REQUIREMENTS,
  isValidPassword,
  isValidPasswordInput,
  passwordInputRequiredMessage,
  passwordRequiredMessage,
  passwordValidationMessage,
  type PasswordRequirement,
} from "@/lib/validation/password";

// Strong 10-character and 9-character passwords used for the length boundary.
const STRONG_10 = "Abcdef123!";
const STRONG_9 = "Abcdef12!";
const STRONG_128 = `Abcdef123!${"a".repeat(118)}`;
const STRONG_129 = `Abcdef123!${"a".repeat(119)}`;
const ALL_WHITESPACE = " ".repeat(15);

function requirementById(id: string): PasswordRequirement {
  const requirement = PASSWORD_REQUIREMENTS.find((rule) => rule.id === id);
  if (!requirement) {
    throw new Error(`no password requirement with id "${id}"`);
  }
  return requirement;
}

describe("isValidPassword", () => {
  it.each([
    { password: STRONG_10, expected: true },
    { password: STRONG_128, expected: true },
    { password: "abcdefghij", expected: false },
    { password: STRONG_9, expected: false },
    { password: STRONG_129, expected: false },
    { password: "Aa1!🇮🇳", expected: false },
    { password: ALL_WHITESPACE, expected: false },
  ])("$password -> $expected", ({ password, expected }) => {
    expect(isValidPassword(password)).toBe(expected);
  });

  it("accepts a 10-character strong password but rejects a 9-character one", () => {
    expect(isValidPassword(STRONG_10)).toBe(true);
    expect(STRONG_10).toHaveLength(10);
    expect(isValidPassword(STRONG_9)).toBe(false);
    expect(STRONG_9).toHaveLength(9);
  });
});

describe("length counting uses codepoints", () => {
  it("counts codepoints, not UTF-16 units, for a single astral character", () => {
    expect("😀".length).toBe(2);
    expect(Array.from("😀").length).toBe(1);
  });

  it("measures the flag emoji as two regional-indicator codepoints", () => {
    // "🇮🇳" is a pair of regional-indicator codepoints (U+1F1EE U+1F1F3),
    // each stored as two UTF-16 units: .length is 4 and Array.from yields
    // 2. The rules count via Array.from, so "Aa1!🇮🇳" measures 6 codepoints
    // — under the 10-codepoint minimum.
    expect("🇮🇳".length).toBe(4);
    expect(Array.from("🇮🇳").length).toBe(2);
    expect(Array.from("Aa1!🇮🇳").length).toBe(6);
  });

  it("counts 10 emoji as 10 codepoints, satisfying the length requirement", () => {
    expect(requirementById("length").met("😀".repeat(10))).toBe(true);
  });

  it("rejects 9 emoji even though they span 18 UTF-16 units", () => {
    expect("😀".repeat(9).length).toBe(18);
    expect(requirementById("length").met("😀".repeat(9))).toBe(false);
  });

  it("still fails an all-emoji password for the other requirements", () => {
    expect(isValidPassword("😀".repeat(10))).toBe(false);
  });

  it("passes a 10-character ASCII password", () => {
    expect(isValidPassword(STRONG_10)).toBe(true);
  });
});

describe("PASSWORD_REQUIREMENTS", () => {
  it("contains every requirement id in order", () => {
    expect(PASSWORD_REQUIREMENTS.map((rule) => rule.id)).toEqual([
      "length",
      "uppercase",
      "lowercase",
      "number",
      "special",
    ]);
  });

  it("gives every requirement a non-empty label", () => {
    for (const rule of PASSWORD_REQUIREMENTS) {
      expect(rule.label.length).toBeGreaterThan(0);
    }
  });

  it.each(
    PASSWORD_REQUIREMENTS,
  )("$id met() is pure: same input, same answer", (rule) => {
    const samples = [
      STRONG_10,
      "abcdefghij",
      "Àbcdéfghij",
      "😀".repeat(12),
      ALL_WHITESPACE,
    ];
    for (const password of samples) {
      expect(rule.met(password)).toBe(rule.met(password));
    }
  });

  it("checks the length requirement against the exported bounds", () => {
    expect(requirementById("length").met(STRONG_9)).toBe(false);
    expect(requirementById("length").met(STRONG_10)).toBe(true);
    expect(requirementById("length").met(STRONG_128)).toBe(true);
    expect(requirementById("length").met(STRONG_129)).toBe(false);
  });
});

describe("accented letters count as letters (Àbcdéfghij)", () => {
  const accented = "Àbcdéfghij";

  it("meets the length requirement (10 codepoints)", () => {
    expect(requirementById("length").met(accented)).toBe(true);
  });

  it("meets the uppercase requirement (À is an uppercase letter)", () => {
    expect(requirementById("uppercase").met(accented)).toBe(true);
  });

  it("meets the lowercase requirement", () => {
    expect(requirementById("lowercase").met(accented)).toBe(true);
  });

  it("does not meet the number requirement", () => {
    expect(requirementById("number").met(accented)).toBe(false);
  });

  it("does not meet the special-character requirement", () => {
    expect(requirementById("special").met(accented)).toBe(false);
  });
});

describe("password copy and bounds", () => {
  it("exports the documented bounds", () => {
    expect(MIN_PASSWORD_LENGTH).toBe(10);
    expect(MAX_PASSWORD_LENGTH).toBe(128);
  });

  it("returns the validation message verbatim", () => {
    expect(passwordValidationMessage()).toBe(
      "Password must be 10-128 characters and include an uppercase letter, a lowercase letter, a number and a special character",
    );
  });

  it("returns the required-field copy", () => {
    expect(passwordRequiredMessage()).toBe("Enter a password.");
  });

  it("returns the input-required copy", () => {
    expect(passwordInputRequiredMessage()).toBe("Enter your password.");
  });
});

describe("isValidPasswordInput", () => {
  it.each([
    { note: "empty string", password: "", expected: false },
    { note: "single character", password: "x", expected: true },
    {
      note: "at the maximum length",
      password: "a".repeat(MAX_PASSWORD_LENGTH),
      expected: true,
    },
    {
      note: "one past the maximum length",
      password: "a".repeat(MAX_PASSWORD_LENGTH + 1),
      expected: false,
    },
  ])("$note -> $expected", ({ password, expected }) => {
    expect(isValidPasswordInput(password)).toBe(expected);
  });

  it("counts codepoints, not UTF-16 units", () => {
    expect("😀".repeat(MAX_PASSWORD_LENGTH).length).toBe(256);
    expect(isValidPasswordInput("😀".repeat(MAX_PASSWORD_LENGTH))).toBe(true);
    expect(isValidPasswordInput("😀".repeat(MAX_PASSWORD_LENGTH + 1))).toBe(
      false,
    );
  });
});
