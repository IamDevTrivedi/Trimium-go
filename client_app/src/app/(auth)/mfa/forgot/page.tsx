import type { Metadata } from "next";
import { MfaForgotPage } from "@/features/auth/mfa/forgot-page";

export const metadata: Metadata = {
  title: "Turn off MFA — Trimium",
  description: "Turn off two-factor authentication with a recovery code.",
};

export default function Page() {
  return <MfaForgotPage />;
}
