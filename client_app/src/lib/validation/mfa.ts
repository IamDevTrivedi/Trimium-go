export const RECOVERY_CODE_LENGTH = 10;
export const MFA_CODE_LENGTH = 6;
export const MFA_DEVICE_NAME_MAX_LENGTH = 50;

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

export function isValidMfaDeviceName(name: string): boolean {
  const length = Array.from(name).length;
  return (
    name === name.trim() && length >= 1 && length <= MFA_DEVICE_NAME_MAX_LENGTH
  );
}

export function mfaDeviceNameValidationMessage(): string {
  return `Device name must be 1-${MFA_DEVICE_NAME_MAX_LENGTH} characters`;
}

export function mfaDeviceNameRequiredMessage(): string {
  return "Enter a device name.";
}
