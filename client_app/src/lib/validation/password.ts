export const MIN_PASSWORD_LENGTH = 10;
export const MAX_PASSWORD_LENGTH = 128;

export type PasswordRequirement = {
  id: string;
  label: string;
  met: (password: string) => boolean;
};

const UPPERCASE_PATTERN = /\p{Lu}/u;
const LOWERCASE_PATTERN = /\p{Ll}/u;
const NUMBER_PATTERN = /\p{Nd}/u;
const NON_SPECIAL_PATTERN = /\p{Lu}|\p{Ll}|\p{Nd}|\s/u;

export const PASSWORD_REQUIREMENTS: PasswordRequirement[] = [
  {
    id: "length",
    label: "10–128 characters",
    met: (password) => {
      const length = Array.from(password).length;
      return length >= MIN_PASSWORD_LENGTH && length <= MAX_PASSWORD_LENGTH;
    },
  },
  {
    id: "uppercase",
    label: "An uppercase letter",
    met: (password) => UPPERCASE_PATTERN.test(password),
  },
  {
    id: "lowercase",
    label: "A lowercase letter",
    met: (password) => LOWERCASE_PATTERN.test(password),
  },
  {
    id: "number",
    label: "A number",
    met: (password) => NUMBER_PATTERN.test(password),
  },
  {
    id: "special",
    label: "A special character",
    met: (password) =>
      Array.from(password).some((char) => !NON_SPECIAL_PATTERN.test(char)),
  },
];

export function isValidPassword(password: string): boolean {
  return PASSWORD_REQUIREMENTS.every((rule) => rule.met(password));
}

export function passwordValidationMessage(): string {
  return `Password must be ${MIN_PASSWORD_LENGTH}-${MAX_PASSWORD_LENGTH} characters and include an uppercase letter, a lowercase letter, a number and a special character`;
}

export function passwordRequiredMessage(): string {
  return "Enter a password.";
}

export function isValidPasswordInput(password: string): boolean {
  const length = Array.from(password).length;
  return length >= 1 && length <= MAX_PASSWORD_LENGTH;
}

export function passwordInputRequiredMessage(): string {
  return "Enter your password.";
}
