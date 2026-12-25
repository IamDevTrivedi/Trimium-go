type EmailRuleError = "alias" | "lowercase" | "invalid" | null;

const ATOM = "[a-z0-9!#$%&'*/=?^_`{|}~-]+";
const DOT_ATOM = `${ATOM}(?:\\.${ATOM})*`;
const DOMAIN_LITERAL = "\\[[\\x21-\\x5a\\x5e-\\x7e]+\\]";
const EMAIL_PATTERN = new RegExp(
  `^${DOT_ATOM}@(${DOT_ATOM}|${DOMAIN_LITERAL})$`,
);

function emailRule(raw: string): EmailRuleError {
  for (const char of raw) {
    if ((char.codePointAt(0) ?? 0) >= 128) {
      return "invalid";
    }
  }

  if (raw.includes("+")) {
    return "alias";
  }

  if (raw !== raw.toLowerCase()) {
    return "lowercase";
  }

  if (!EMAIL_PATTERN.test(raw)) {
    return "invalid";
  }

  return null;
}

export function isValidEmail(raw: string): boolean {
  return emailRule(raw) === null;
}

export function emailValidationMessage(raw: string): string {
  const err = emailRule(raw);
  if (err === "alias") {
    return "Email aliases are not allowed";
  }
  if (err === "lowercase") {
    return "Email must be lowercase";
  }
  return "Invalid email address";
}

export function emailRequiredMessage(): string {
  return "Enter your email address.";
}
