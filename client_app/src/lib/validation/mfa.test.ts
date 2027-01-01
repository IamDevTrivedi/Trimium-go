import { describe, expect, it } from "vitest";
import {
  isValidMfaCode,
  isValidMfaDeviceName,
  isValidMfaRecoveryCode,
  MFA_CODE_LENGTH,
  MFA_DEVICE_NAME_MAX_LENGTH,
  mfaCodeRequiredMessage,
  mfaCodeValidationMessage,
  mfaDeviceNameRequiredMessage,
  mfaDeviceNameValidationMessage,
  mfaRecoveryCodeRequiredMessage,
  mfaRecoveryCodeValidationMessage,
  RECOVERY_CODE_LENGTH,
} from "@/lib/validation/mfa";

describe("isValidMfaCode", () => {
  it.each([
    { code: "123456", expected: true, note: "six digits" },
    { code: "000000", expected: true, note: "leading zeros" },
    { code: "12345", expected: false, note: "one digit short" },
    { code: "1234567", expected: false, note: "one digit long" },
    { code: "12345a", expected: false, note: "letter in place of a digit" },
    { code: "12 456", expected: false, note: "space in place of a digit" },
    { code: "", expected: false, note: "empty" },
    {
      code: "١٢٣٤٥٦",
      expected: false,
      note: "Arabic-Indic digits: the \\d class is ASCII-only",
    },
  ])("$note -> $expected", ({ code, expected }) => {
    expect(isValidMfaCode(code)).toBe(expected);
  });
});

describe("isValidMfaRecoveryCode", () => {
  it.each([
    { code: "1234567890", expected: true, note: "ten characters" },
    {
      code: "abcdefghij",
      expected: true,
      note: "length is the only rule: any ten characters pass",
    },
    {
      code: " 12345678 ",
      expected: true,
      note: "leading/trailing spaces count toward the length",
    },
    {
      code: "😀".repeat(5),
      expected: true,
      note: "five emoji span ten UTF-16 units",
    },
    {
      code: "😀".repeat(10),
      expected: false,
      note: "ten emoji span twenty UTF-16 units",
    },
    { code: "123456789", expected: false, note: "nine characters" },
    { code: "12345678901", expected: false, note: "eleven characters" },
    { code: "", expected: false, note: "empty" },
  ])("$note -> $expected", ({ code, expected }) => {
    expect(isValidMfaRecoveryCode(code)).toBe(expected);
  });

  it("measures recovery codes in UTF-16 units, not codepoints", () => {
    // Unlike the device-name validator, the recovery code checks the raw
    // string length, so surrogate pairs count as two characters.
    expect("😀".repeat(5).length).toBe(RECOVERY_CODE_LENGTH);
    expect(Array.from("😀".repeat(5))).toHaveLength(5);
  });
});

describe("isValidMfaDeviceName", () => {
  it.each([
    { name: "iPhone", expected: true, note: "plain name" },
    { name: "x", expected: true, note: "single character" },
    { name: "", expected: false, note: "empty" },
    { name: " iPhone", expected: false, note: "leading space is not trimmed" },
    { name: "iPhone ", expected: false, note: "trailing space is not trimmed" },
    { name: " ", expected: false, note: "single space trims to empty" },
    { name: "a".repeat(50), expected: true, note: "maximum length" },
    { name: "a".repeat(51), expected: false, note: "one past the maximum" },
    {
      name: 'iPad Pro 11"',
      expected: true,
      note: "any characters are allowed",
    },
    {
      name: "😀".repeat(50),
      expected: true,
      note: "50 codepoints (100 UTF-16 units) still fits",
    },
    {
      name: "😀".repeat(51),
      expected: false,
      note: "51 codepoints does not fit",
    },
  ])("$note -> $expected", ({ name, expected }) => {
    expect(isValidMfaDeviceName(name)).toBe(expected);
  });

  it("measures device names in codepoints, not UTF-16 units", () => {
    expect("😀".repeat(50).length).toBe(100);
    expect(Array.from("😀".repeat(50))).toHaveLength(
      MFA_DEVICE_NAME_MAX_LENGTH,
    );
  });
});

describe("copy", () => {
  it("exports the documented lengths", () => {
    expect(MFA_CODE_LENGTH).toBe(6);
    expect(RECOVERY_CODE_LENGTH).toBe(10);
    expect(MFA_DEVICE_NAME_MAX_LENGTH).toBe(50);
  });

  it("returns the code messages verbatim", () => {
    expect(mfaCodeValidationMessage()).toBe(
      "Authentication code must be 6 digits",
    );
    expect(mfaCodeRequiredMessage()).toBe("Enter the 6-digit code.");
  });

  it("returns the recovery-code messages verbatim", () => {
    expect(mfaRecoveryCodeValidationMessage()).toBe("Invalid recovery code");
    expect(mfaRecoveryCodeRequiredMessage()).toBe("Enter a recovery code.");
  });

  it("returns the device-name messages verbatim", () => {
    expect(mfaDeviceNameValidationMessage()).toBe(
      "Device name must be 1-50 characters",
    );
    expect(mfaDeviceNameRequiredMessage()).toBe("Enter a device name.");
  });
});
