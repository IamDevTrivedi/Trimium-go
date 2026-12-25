export const RECOVERY_CODE_LENGTH = 10;
export const MFA_CODE_LENGTH = 6;

export function isValidMfaRecoveryCode(code: string): boolean {
  return code.length === RECOVERY_CODE_LENGTH;
}

export function mfaRecoveryCodeValidationMessage(): string {
  return "Invalid recovery code";
}

export function mfaRecoveryCodeRequiredMessage(): string {
  return "Enter a recovery code.";
}

export function isValidMfaCode(code: string): boolean {
  return code.length === MFA_CODE_LENGTH && /^\d+$/.test(code);
}

export function mfaCodeValidationMessage(): string {
  return `Authentication code must be ${MFA_CODE_LENGTH} digits`;
}

export function mfaCodeRequiredMessage(): string {
  return `Enter the ${MFA_CODE_LENGTH}-digit code.`;
}
