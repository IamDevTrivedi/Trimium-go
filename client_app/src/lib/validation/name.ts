export const MIN_NAME_LENGTH = 1;
export const MAX_NAME_LENGTH = 50;

const LETTER_PATTERN = /^\p{L}$/u;
const MARK_PATTERN = /^\p{M}$/u;

export function isValidName(name: string): boolean {
  const chars = Array.from(name);
  if (chars.length < MIN_NAME_LENGTH || chars.length > MAX_NAME_LENGTH) {
    return false;
  }
  if (name !== name.trim()) {
    return false;
  }

  let hasLetter = false;
  for (const char of chars) {
    if (LETTER_PATTERN.test(char)) {
      hasLetter = true;
    } else if (
      !MARK_PATTERN.test(char) &&
      char !== " " &&
      char !== "-" &&
      char !== "'"
    ) {
      return false;
    }
  }

  return hasLetter;
}

export function firstNameValidationMessage(): string {
  return `First name must be ${MIN_NAME_LENGTH}-${MAX_NAME_LENGTH} characters and contain only letters, spaces, hyphens and apostrophes`;
}

export function lastNameValidationMessage(): string {
  return `Last name must be ${MIN_NAME_LENGTH}-${MAX_NAME_LENGTH} characters and contain only letters, spaces, hyphens and apostrophes`;
}

export function firstNameRequiredMessage(): string {
  return "Enter your first name.";
}

export function lastNameRequiredMessage(): string {
  return "Enter your last name.";
}
