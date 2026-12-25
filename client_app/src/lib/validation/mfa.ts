export const RECOVERY_CODE_LENGTH = 10;

export function isValidMfaRecoveryCode(code: string): boolean {
  return code.length === RECOVERY_CODE_LENGTH;
}

export function mfaRecoveryCodeValidationMessage(): string {
  return "Invalid recovery code";
}

export function mfaRecoveryCodeRequiredMessage(): string {
  return "Enter a recovery code.";
}
