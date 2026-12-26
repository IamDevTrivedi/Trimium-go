"use client";

import {
  Progress,
  ProgressLabel,
  ProgressValue,
} from "@/components/ui/progress";
import { PASSWORD_REQUIREMENTS } from "@/lib/validation/password";

function getStrengthLabel(met: number): string {
  if (met <= 2) {
    return "Weak";
  }
  if (met === 3) {
    return "Fair";
  }
  if (met === 4) {
    return "Good";
  }
  return "Strong";
}

export function PasswordStrengthMeter({ password }: { password: string }) {
  if (password === "") {
    return null;
  }

  const met = PASSWORD_REQUIREMENTS.filter((rule) => rule.met(password)).length;
  const label = getStrengthLabel(met);

  return (
    <Progress
      value={met}
      max={PASSWORD_REQUIREMENTS.length}
      aria-label="Password strength"
      className="gap-1.5"
    >
      <ProgressLabel>Password strength</ProgressLabel>
      <ProgressValue>{() => label}</ProgressValue>
    </Progress>
  );
}
