import type { Metadata } from "next";
import { MfaForgotPage } from "@/features/auth/mfa/forgot-page";

export const metadata: Metadata = {
  title: "Turn off MFA",
  description:
    "Enter your email, password, and a recovery code to turn off MFA on your Trimium account.",
};

export default function Page() {
  return <MfaForgotPage />;
}
