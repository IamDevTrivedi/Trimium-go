import fc from "fast-check";
import { describe, expect, it } from "vitest";
import { isValidEmail } from "@/lib/validation/email";
import {
  isValidMfaCode,
  isValidMfaDeviceName,
  isValidMfaRecoveryCode,
} from "@/lib/validation/mfa";
import { isValidName } from "@/lib/validation/name";
import { isValidPassword } from "@/lib/validation/password";
import { isValidUsername } from "@/lib/validation/username";

const NUM_RUNS = 100;

// fast-check v3's `string()` only draws printable ASCII graphemes, so
// fullUnicodeString (any code point) and string16bits (possibly lone
// surrogates) are combined to make the never-throws input space genuinely
// arbitrary.
const arbitraryUnicode = fc.oneof(fc.fullUnicodeString(), fc.string16bits());

describe("validation fuzz properties", () => {
  it("never throws for arbitrary unicode input", () => {
    const validators: ReadonlyArray<{
      name: string;
      validate: (raw: string) => boolean;
    }> = [
      { name: "isValidEmail", validate: isValidEmail },
      { name: "isValidPassword", validate: isValidPassword },
      { name: "isValidUsername", validate: isValidUsername },
      { name: "isValidName", validate: isValidName },
      { name: "isValidMfaCode", validate: isValidMfaCode },
      { name: "isValidMfaDeviceName", validate: isValidMfaDeviceName },
      { name: "isValidMfaRecoveryCode", validate: isValidMfaRecoveryCode },
    ];

    fc.assert(
      fc.property(arbitraryUnicode, (raw) => {
        for (const { name, validate } of validators) {
          try {
            validate(raw);
          } catch (error) {
            // fast-check fails the property when its predicate throws, so
            // rethrowing with the culprit named reports it on the counterexample.
            throw new Error(
              `${name} threw for ${JSON.stringify(raw)}: ${String(error)}`,
            );
          }
        }
      }),
      { numRuns: NUM_RUNS },
    );
  });

  it("accepts usernames that are valid by construction", () => {
    // 3-30 characters drawn from [A-Za-z0-9_] satisfy every username rule.
    const usernameArb = fc.stringMatching(/^[A-Za-z0-9_]{3,30}$/);

    fc.assert(
      fc.property(usernameArb, (username) => {
        expect(isValidUsername(username)).toBe(true);
      }),
      { numRuns: NUM_RUNS },
    );
  });

  it("accepts passwords that are valid by construction", () => {
    // One character from each required class plus padding from the union of
    // all classes: 4 mandatory + 6..20 padding = 10..24 code points, inside
    // the 10-128 window, and the special char is neither letter, digit nor
    // whitespace so the "special" rule is met too.
    const upper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ".split("");
    const lower = "abcdefghijklmnopqrstuvwxyz".split("");
    const digits = "0123456789".split("");
    const specials = "!@#$%".split("");
    const paddingPool = fc.constantFrom(
      ...upper,
      ...lower,
      ...digits,
      ...specials,
    );

    const passwordArb = fc
      .tuple(
        fc.constantFrom(...upper),
        fc.constantFrom(...lower),
        fc.constantFrom(...digits),
        fc.constantFrom(...specials),
        fc.array(paddingPool, { minLength: 6, maxLength: 20 }),
      )
      .map(
        ([upperChar, lowerChar, digit, special, padding]) =>
          upperChar + lowerChar + digit + special + padding.join(""),
      );

    fc.assert(
      fc.property(passwordArb, (password) => {
        expect(isValidPassword(password)).toBe(true);
      }),
      { numRuns: NUM_RUNS },
    );
  });

  it("accepts names that are valid by construction", () => {
    // Words of letters (any unicode letter, astral included), hyphens and
    // apostrophes joined by single spaces: the first character is a letter
    // (so the name has one and is left-trimmed), words never contain
    // whitespace (so the name is right-trimmed), and the 8 + 4*7 + 4 = 40
    // code point ceiling stays under the 50 limit.
    const letterArb = fc.fullUnicode().filter((char) => /^\p{L}$/u.test(char));
    const wordCharArb = fc.oneof(letterArb, fc.constantFrom("-", "'"));
    const firstWordArb = fc
      .tuple(letterArb, fc.array(wordCharArb, { maxLength: 7 }))
      .map(([letter, rest]) => letter + rest.join(""));
    const tailWordArb = fc
      .array(wordCharArb, { minLength: 1, maxLength: 7 })
      .map((chars) => chars.join(""));

    const nameArb = fc
      .tuple(firstWordArb, fc.array(tailWordArb, { maxLength: 4 }))
      .map(([first, tail]) => [first, ...tail].join(" "));

    fc.assert(
      fc.property(nameArb, (name) => {
        expect(isValidName(name)).toBe(true);
      }),
      { numRuns: NUM_RUNS },
    );
  });
});
