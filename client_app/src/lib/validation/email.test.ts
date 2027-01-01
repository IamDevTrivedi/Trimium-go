import { describe, expect, it } from "vitest";
import {
  emailRequiredMessage,
  emailValidationMessage,
  isValidEmail,
} from "@/lib/validation/email";

describe("isValidEmail", () => {
  it.each([
    { raw: "user@example.com", expected: true },
    { raw: "user@example", expected: true },
    { raw: "user@[127.0.0.1]", expected: true },
    { raw: "User@Example.com", expected: false },
    { raw: "user+tag@example.com", expected: false },
    { raw: "@example.com", expected: false },
    { raw: "user@", expected: false },
    { raw: "", expected: false },
    { raw: "usér@example.com", expected: false },
  ])('"$raw" -> $expected', ({ raw, expected }) => {
    expect(isValidEmail(raw)).toBe(expected);
  });
});

describe("emailValidationMessage", () => {
  // The rule order in email.ts is: non-ASCII codepoint, then alias ("+"),
  // then lowercase, then the address pattern. The rows below pin each
  // error class and the precedence between them.
  it.each([
    {
      raw: "user@example.com",
      message: "Invalid email address",
      note: "valid addresses fall through to the invalid copy",
    },
    {
      raw: "User@Example.com",
      message: "Email must be lowercase",
      note: "lowercase error class",
    },
    {
      raw: "user+tag@example.com",
      message: "Email aliases are not allowed",
      note: "alias error class",
    },
    {
      raw: "User+tag@example.com",
      message: "Email aliases are not allowed",
      note: "alias is reported before lowercase",
    },
    {
      raw: "User",
      message: "Email must be lowercase",
      note: "lowercase is reported before the pattern check",
    },
    {
      raw: "Üser+tag@Example.com",
      message: "Invalid email address",
      note: "non-ASCII is reported before alias and lowercase",
    },
    {
      raw: "user@example",
      message: "Invalid email address",
      note: "single-atom domain is valid, so the message falls through to the invalid copy",
    },
    {
      raw: "@example.com",
      message: "Invalid email address",
      note: "no local part",
    },
    { raw: "user@", message: "Invalid email address", note: "empty domain" },
    {
      raw: "user@@example.com",
      message: "Invalid email address",
      note: "two at-signs",
    },
    {
      raw: "user@example..com",
      message: "Invalid email address",
      note: "consecutive dots",
    },
    { raw: "", message: "Invalid email address", note: "empty input" },
    {
      raw: "usér@example.com",
      message: "Invalid email address",
      note: "non-ASCII codepoint",
    },
  ])('"$raw" -> "$message" ($note)', ({ raw, message }) => {
    expect(emailValidationMessage(raw)).toBe(message);
  });
});

describe("emailRequiredMessage", () => {
  it("returns the required-field copy", () => {
    expect(emailRequiredMessage()).toBe("Enter your email address.");
  });
});
