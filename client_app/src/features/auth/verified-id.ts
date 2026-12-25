import { useEffect, useState } from "react";

export const VERIFIED_ID_KEYS = {
  signUpCreate: "trimium.signup.create.cid",
  resetPasswordComplete: "trimium.reset-password.complete.rid",
} as const;

type VerifiedIdKey = (typeof VERIFIED_ID_KEYS)[keyof typeof VERIFIED_ID_KEYS];

export function rememberVerifiedId(key: VerifiedIdKey, id: string): void {
  window.sessionStorage.setItem(key, id);
}

export function forgetVerifiedId(key: VerifiedIdKey): void {
  window.sessionStorage.removeItem(key);
}

export function useVerifiedId(key: VerifiedIdKey, id: string): boolean | null {
  const [isVerified, setIsVerified] = useState<boolean | null>(null);

  useEffect(() => {
    setIsVerified(window.sessionStorage.getItem(key) === id);
  }, [key, id]);

  return isVerified;
}
