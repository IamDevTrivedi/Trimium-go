export const MIN_USERNAME_LENGTH = 3;
export const MAX_USERNAME_LENGTH = 30;

const USERNAME_PATTERN = /^[A-Za-z0-9_]+$/;

export function isValidUsername(username: string): boolean {
  const length = Array.from(username).length;
  if (length < MIN_USERNAME_LENGTH || length > MAX_USERNAME_LENGTH) {
    return false;
  }

  return USERNAME_PATTERN.test(username);
}

export function usernameValidationMessage(): string {
  return `Username must be ${MIN_USERNAME_LENGTH}-${MAX_USERNAME_LENGTH} characters and contain only letters, numbers and underscores`;
}

export function usernameRequiredMessage(): string {
  return "Enter a username.";
}
